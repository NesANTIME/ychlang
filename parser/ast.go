package parser

type Recipe struct {
	Metadata     *Metadata
	Services     []string
	Instructions []Instruction
}

type Metadata struct {
	Author string
	Name   string
}

type Instruction interface {
	instructionNode()
}

// ssh.download("URL")
type CallExpression struct {
	Service  string
	Method   string
	Argument string
}

func (CallExpression) instructionNode() {}

// ssh.config { ... }
type ConfigBlock struct {
	Service    string
	Properties []Property
}

func (ConfigBlock) instructionNode() {}

type Property struct {
	Name  string
	Value any
}
