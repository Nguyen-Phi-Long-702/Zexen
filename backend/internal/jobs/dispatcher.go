package jobs

import (
	"context"
	"regexp"
	"sync"
	"time"

	"zexen/internal/config"
	"zexen/internal/lib/cloudinary"
	"zexen/internal/lib/lexical"
	"zexen/internal/lib/supabase"
)

type Dispatcher struct {
	cfg config.Config
	mu sync.Mutex
	running bool
	closed bool
	cancel context.CancelFunc
	wg sync.WaitGroup
	embed func(context.Context, job) []float32
}

func New(cfg config.Config) *Dispatcher {
	return &Dispatcher{cfg: cfg, embed: func(ctx context.Context, j job) []float32 {
		if ctx.Err() != nil {
			return nil
		}
		return lexical.Embed(j.Caption, j.Hashtags)
	}}
}

func (d *Dispatcher) Trigger(admin bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.running || d.closed || d.cfg.Key == "" {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	d.running, d.cancel = true, cancel
	d.wg.Add(1)
	go func() {
		defer d.wg.Done()
		defer cancel()
		defer func() {
			d.mu.Lock()
			d.running = false
			d.mu.Unlock()
		}()
		limit := 5
		if admin {
			limit = 20
		}
		cleanup, embedding := true, d.embed != nil
		for limit > 0 && ctx.Err() == nil && (cleanup || embedding) {
			if cleanup {
				cleanup = d.step(ctx, "claim_cleanup")
				if cleanup {
					limit--
				}
			}
			if embedding && limit > 0 && ctx.Err() == nil {
				embedding = d.step(ctx, "claim_embedding")
				if embedding {
					limit--
				}
			}
		}
	}()
}

func (d *Dispatcher) Close() {
	d.mu.Lock()
	d.closed = true
	if d.cancel != nil {
		d.cancel()
	}
	d.mu.Unlock()
	d.wg.Wait()
}

type job struct {
	Caption string `json:"caption"`
	Hashtags []string `json:"hashtags"`
	ID string `json:"id"`
	Token string `json:"token"`
	Key string `json:"key"`
	Target string `json:"target"`
	Resource string `json:"resource"`
	PublicID string `json:"public_id"`
	AuthID string `json:"auth_id"`
	Version *int64 `json:"version"`
	Safe bool `json:"safe"`
}

var uuid = regexp.MustCompile(`^[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}$`)

func (d *Dispatcher) step(parent context.Context, name string) bool {
	ctx, cancel := context.WithTimeout(parent, 30*time.Second)
	defer cancel()
	rpc := func(path string, args map[string]any, out any) bool {
		return supabase.Admin(ctx,d.cfg,"POST","/rest/v1/rpc/"+path,args,out)==nil
	}
	var j *job
	if !rpc(name,map[string]any{},&j) || j==nil || !uuid.MatchString(j.ID) || !uuid.MatchString(j.Token) {
		return false
	}
	if name=="claim_embedding" {
		task, stop := context.WithTimeout(ctx,15*time.Second)
		defer stop()
		vector := d.embed(task, *j)
		if task.Err() != nil {
			vector = nil
		}
		var ok bool
		return rpc("finish_embedding", map[string]any{
			"p_id":j.ID, "p_token":j.Token, "p_contract":lexical.Contract, "p_vector":vector,
		}, &ok) && ok
	}
	args := map[string]any{"p_id":j.ID,"p_token":j.Token,"p_key":j.Key,"p_version":j.Version}
	check := func(version int64) bool {
		if version>0 {
			args["p_version"]=version
		}
		var permitted bool
		return rpc("check_cleanup",args,&permitted) && permitted
	}
	result, wait := "UNSAFE",0
	switch {
	case j.Safe && j.Target=="ASSET" && j.Key=="cloudinary/"+j.Resource+"/"+j.PublicID:
		var version int64
		if j.Version!=nil {
			version=*j.Version
		}
		result, wait=cloudinary.Cleanup(ctx,d.cfg,j.Resource,j.PublicID,version,check)
	case j.Safe && j.Target=="AUTH_USER" && j.Version==nil && uuid.MatchString(j.AuthID) && j.Key=="supabase/"+j.AuthID:
		path := "/auth/v1/admin/users/"+j.AuthID
		var principal struct { ID string `json:"id"` }
		result="UNKNOWN"
		f:=supabase.Admin(ctx,d.cfg,"GET",path,nil,&principal)
		if f!=nil && f.Status==404 && f.Reason=="user_not_found" {
			result="ABSENT"
		} else if f==nil && principal.ID==j.AuthID && check(0) {
			if supabase.Admin(ctx,d.cfg,"DELETE",path,nil,nil)==nil {
				result="DESTROYED"
			}
		}
	}
	args["p_result"],args["p_wait"]=result,wait
	var ok bool
	return rpc("finish_cleanup",args,&ok) && ok
}
