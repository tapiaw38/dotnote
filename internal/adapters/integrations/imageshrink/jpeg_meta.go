package imageshrink

import "encoding/binary"

func rgbICC(profile []byte) bool {
	return len(profile) >= 20 && string(profile[16:20]) == "RGB "
}

func jpegOrientation(data []byte) int {
	exif := jpegExif(data)
	if len(exif) < 8 {
		return 1
	}
	var order binary.ByteOrder = binary.LittleEndian
	if string(exif[:2]) == "MM" {
		order = binary.BigEndian
	} else if string(exif[:2]) != "II" {
		return 1
	}
	if len(exif) < 8 {
		return 1
	}
	offset := int(order.Uint32(exif[4:8]))
	return ifdOrientation(exif, offset, order)
}

func ifdOrientation(exif []byte, offset int, order binary.ByteOrder) int {
	if offset < 0 || offset+2 > len(exif) {
		return 1
	}
	count := int(order.Uint16(exif[offset : offset+2]))
	cursor := offset + 2
	for i := 0; i < count; i++ {
		if cursor+12 > len(exif) {
			return 1
		}
		tag := order.Uint16(exif[cursor : cursor+2])
		if tag == 0x0112 {
			value := int(order.Uint16(exif[cursor+8 : cursor+10]))
			if value >= 1 && value <= 8 {
				return value
			}
			return 1
		}
		cursor += 12
	}
	return 1
}

func jpegExif(data []byte) []byte {
	for _, segment := range jpegSegments(data) {
		if segment.marker == 0xe1 && len(segment.payload) > 6 && string(segment.payload[:6]) == "Exif\x00\x00" {
			return segment.payload[6:]
		}
	}
	return nil
}

func jpegProfile(data []byte) []byte {
	type chunk struct {
		index int
		data  []byte
	}
	var chunks []chunk
	total := 0
	for _, segment := range jpegSegments(data) {
		if segment.marker != 0xe2 || len(segment.payload) < 14 || string(segment.payload[:12]) != "ICC_PROFILE\x00" {
			continue
		}
		index := int(segment.payload[12])
		count := int(segment.payload[13])
		if index < 1 || count < 1 || index > count {
			return nil
		}
		if total == 0 {
			total = count
		}
		if count != total {
			return nil
		}
		chunks = append(chunks, chunk{index: index, data: append([]byte(nil), segment.payload[14:]...)})
	}
	if total == 0 || len(chunks) != total {
		return nil
	}
	ordered := make([][]byte, total)
	for _, item := range chunks {
		if ordered[item.index-1] != nil {
			return nil
		}
		ordered[item.index-1] = item.data
	}
	var profile []byte
	for _, part := range ordered {
		if part == nil {
			return nil
		}
		profile = append(profile, part...)
	}
	return profile
}

func insertICC(jpegBytes, profile []byte) []byte {
	if len(jpegBytes) < 2 || jpegBytes[0] != 0xff || jpegBytes[1] != 0xd8 || len(profile) == 0 {
		return jpegBytes
	}
	const chunkLimit = 65519
	count := (len(profile) + chunkLimit - 1) / chunkLimit
	out := []byte{0xff, 0xd8}
	for index := 0; index < count; index++ {
		start := index * chunkLimit
		end := start + chunkLimit
		if end > len(profile) {
			end = len(profile)
		}
		payload := append([]byte("ICC_PROFILE\x00"), byte(index+1), byte(count))
		payload = append(payload, profile[start:end]...)
		length := len(payload) + 2
		out = append(out, 0xff, 0xe2, byte(length>>8), byte(length))
		out = append(out, payload...)
	}
	return append(out, jpegBytes[2:]...)
}

type jpegSegment struct {
	marker  byte
	payload []byte
}

func jpegSegments(data []byte) []jpegSegment {
	if len(data) < 4 || data[0] != 0xff || data[1] != 0xd8 {
		return nil
	}
	var segments []jpegSegment
	cursor := 2
	for cursor+4 <= len(data) {
		if data[cursor] != 0xff {
			return segments
		}
		marker := data[cursor+1]
		if marker == 0xda || marker == 0xd9 {
			return segments
		}
		if marker == 0x01 || marker >= 0xd0 && marker <= 0xd9 {
			cursor += 2
			continue
		}
		length := int(data[cursor+2])<<8 | int(data[cursor+3])
		if length < 2 || cursor+2+length > len(data) {
			return segments
		}
		segments = append(segments, jpegSegment{marker: marker, payload: data[cursor+4 : cursor+2+length]})
		cursor += 2 + length
	}
	return segments
}
