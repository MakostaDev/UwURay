package version

import "fmt"

const (
	Major byte = 26
	Minor byte = 11
	Patch byte = 14
)

func String() string {
	return fmt.Sprintf("%d.%d.%d", Major, Minor, Patch)
}
