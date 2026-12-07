package cus_cli // {{{

import (
	"fmt"
)

// }}}


type Cli struct{// {{{
	Type	string		`arg:"" enum:"send, recv" help:"send or recv"`
	File 	[]string	`arg:"" optional:"" help:"all the files that are to be transfered"`
	IP 	string		`short:"i" optional:"" help:"send to or recieve from a certain IP adress"` 
	Port 	int		`short:"p" optional:"" help:"send to or recieve from a certain Port"` 
}// }}}

func (c *Cli) Validate()error{
	if c.Type=="send" && len(c.File)==0{
		return fmt.Errorf("Select a file to send")
	}
	return nil
}
