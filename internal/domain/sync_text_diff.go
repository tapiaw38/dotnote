package domain

func syncDiff(base, changed []string) ([]syncTextEdit, bool) {
	prefix := 0
	for prefix < len(base) && prefix < len(changed) && base[prefix] == changed[prefix] {
		prefix++
	}
	endBase, endChanged := len(base), len(changed)
	for endBase > prefix && endChanged > prefix && base[endBase-1] == changed[endChanged-1] {
		endBase--
		endChanged--
	}
	left, right := base[prefix:endBase], changed[prefix:endChanged]
	bytes := 0
	for _, line := range left {
		bytes += len(line)
	}
	for _, line := range right {
		bytes += len(line)
	}
	if bytes > SyncDiffMaxChangedBytes256KiB || (len(left)+1)*(len(right)+1) > SyncDiffMaxMatrixCellsOneMillion {
		return nil, false
	}
	width := len(right) + 1
	matrix := make([]int, (len(left)+1)*width)
	for i := len(left) - 1; i >= 0; i-- {
		for j := len(right) - 1; j >= 0; j-- {
			if left[i] == right[j] {
				matrix[i*width+j] = matrix[(i+1)*width+j+1] + 1
			} else {
				matrix[i*width+j] = max(matrix[(i+1)*width+j], matrix[i*width+j+1])
			}
		}
	}
	var edits []syncTextEdit
	i, j := 0, 0
	for i < len(left) || j < len(right) {
		if i < len(left) && j < len(right) && left[i] == right[j] {
			i++
			j++
			continue
		}
		start, startChanged := i, j
		for i < len(left) || j < len(right) {
			if i < len(left) && j < len(right) && left[i] == right[j] {
				break
			}
			if j < len(right) && (i == len(left) || matrix[i*width+j+1] > matrix[(i+1)*width+j]) {
				j++
			} else {
				i++
			}
		}
		edits = append(edits, syncTextEdit{start: prefix + start, end: prefix + i, lines: right[startChanged:j]})
	}
	return edits, true
}
