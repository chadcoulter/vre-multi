// Package skills installs trusted skills linked into the host binary. Additional
// contract.Skill implementations can register via skill.Register(reg.Register).
package skills

import "github.com/chadcoulter/vre-multi/core/tools"

// Install is idempotent and refuses to replace an existing plugin named inspect.
func Install(reg *tools.Registry) error { return reg.RegisterInspect() }
