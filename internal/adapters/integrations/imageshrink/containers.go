package imageshrink

func pngSkipped(data []byte) bool {
	if len(data) < 8 {
		return false
	}
	cursor := 8
	for cursor+12 <= len(data) {
		length := int(data[cursor])<<24 | int(data[cursor+1])<<16 | int(data[cursor+2])<<8 | int(data[cursor+3])
		kind := string(data[cursor+4 : cursor+8])
		if length < 0 || cursor+12+length > len(data) {
			return false
		}
		if kind == "iCCP" || kind == "acTL" {
			return true
		}
		if kind == "IEND" {
			return false
		}
		cursor += 12 + length
	}
	return false
}

func webpHasICC(data []byte) bool {
	if len(data) < 12 {
		return false
	}
	cursor := 12
	for cursor+8 <= len(data) {
		kind := string(data[cursor : cursor+4])
		length := int(data[cursor+4]) | int(data[cursor+5])<<8 | int(data[cursor+6])<<16 | int(data[cursor+7])<<24
		if length < 0 {
			return false
		}
		if kind == "ICCP" {
			return true
		}
		cursor += 8 + length
		if length%2 == 1 {
			cursor++
		}
	}
	return false
}
