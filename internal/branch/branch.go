package branch

import "time"

type Branch struct {
	Name    string
	Path    string
	Comment string
	Created time.Time
}
