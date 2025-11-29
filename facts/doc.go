// Package facts collects host, hardware and cloud metadata similar to Puppet's Facter.
//
// Example:
//
// facts.Register(SystemFacts{})
// all := facts.CollectAll()
//
package facts
