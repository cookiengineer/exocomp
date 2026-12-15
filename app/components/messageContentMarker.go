//go:build wasm

package components

import "hash/fnv"
import "strconv"

func messageContentMarker(content string) string {

	hasher := fnv.New32a()
	hasher.Write([]byte(content))

	return strconv.FormatUint(uint64(hasher.Sum32()), 16)

}
