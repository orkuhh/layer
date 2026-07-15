package hidkb

import "fmt"

// ProbeSolid sends solid red at 100% brightness. Used to verify the pipe.
func (d *Device) ProbeSolid() error {
	fmt.Println("sending solid red via cmd 35...")
	return d.SetSolid(255, 0, 0, 100)
}
