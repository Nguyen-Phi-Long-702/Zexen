package cloudinary

import "encoding/binary"

type movie struct {
	boxes int
	moov  bool
	video bool
	audio bool
	color bool
	avc   bool
}

func inspectMP4(data []byte, v Asset) error {
	var m movie
	if !m.scan(data, "root", 1, uint64(v.Bytes), v) {
		return ErrStream
	}
	if !m.video || !m.color || !m.avc || m.audio != (v.Audio != nil && v.Audio.Codec == "aac") {
		return ErrMetadata
	}
	return nil
}

func (m *movie) scan(data []byte, parent string, depth int, remaining uint64, v Asset) bool {
	if depth > 8 || len(data) == 0 {
		return false
	}
	for len(data) > 0 {
		m.boxes++
		if m.boxes > 4096 || len(data) < 8 {
			return false
		}
		kind := string(data[4:8])
		size, header := uint64(binary.BigEndian.Uint32(data)), uint64(8)
		if size == 1 {
			if len(data) < 16 {
				return false
			}
			size, header = binary.BigEndian.Uint64(data[8:]), 16
		}
		if size < header || size > remaining || m.boxes == 1 && kind != "ftyp" {
			return false
		}
		// Chỉ payload mdat được phép vượt cửa sổ đọc.
		if kind == "mdat" {
			return parent == "root" && m.moov && size > header
		}
		if size > uint64(len(data)) {
			return false
		}
		body := data[header:size]
		data, remaining = data[size:], remaining-size
		nested := false
		switch kind {
		case "moov":
			if parent != "root" || m.moov {
				return false
			}
			m.moov, nested = true, true
		case "trak", "mdia", "minf", "stbl":
			valid := (kind == "trak" && parent == "moov") || (kind == "mdia" && parent == "trak") ||
				(kind == "minf" && parent == "mdia") || (kind == "stbl" && parent == "minf")
			if !valid {
				return false
			}
			nested = true
		case "edts", "dinf", "udta":
			nested = true
		case "stsd":
			if parent != "stbl" || len(body) < 8 || binary.BigEndian.Uint32(body[4:]) != 1 {
				return false
			}
			body, nested = body[8:], true
		case "avc1", "avc3":
			if parent != "stsd" || m.video || len(body) < 78 {
				return false
			}
			w, h := int(binary.BigEndian.Uint16(body[24:])), int(binary.BigEndian.Uint16(body[26:]))
			// MP4 có thể lưu kích thước trước xoay, provider trả kích thước hiển thị.
			if min(w, h) != min(v.Width, v.Height) || max(w, h) != max(v.Width, v.Height) {
				return false
			}
			m.video, nested, body = true, true, body[78:]
		case "mp4a":
			if parent != "stsd" || m.audio || len(body) < 28 {
				return false
			}
			m.audio, nested, body = true, true, body[28:]
		case "avcC":
			if (parent != "avc1" && parent != "avc3") || m.avc || len(body) < 7 || body[0] != 1 {
				return false
			}
			m.avc = true
		case "colr":
			if (parent != "avc1" && parent != "avc3") || m.color || !sdr(body) {
				return false
			}
			m.color = true
		default:
			if parent == "stsd" {
				return false
			}
		}
		if nested && !m.scan(body, kind, depth+1, uint64(len(body)), v) {
			return false
		}
	}
	return parent != "root"
}

func sdr(b []byte) bool {
	known := len(b) == 11 && string(b[:4]) == "nclx" || len(b) == 10 && string(b[:4]) == "nclc"
	if !known {
		return false
	}
	for i := 4; i < 10; i += 2 {
		switch binary.BigEndian.Uint16(b[i:]) {
		case 1, 5, 6:
		default:
			return false
		}
	}
	return true
}
