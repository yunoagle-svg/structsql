// AST node definitions: Program, CreateTable, Insert, Select, Condition, Value; plus a debug printer.
package main

type Program struct {
	Name string 
	Cstsmt []CreateTable
	Istmt []Insert
	Qstmt []Querie
}
type Column struct {
	Name string
	Type Kind
	Size int 
}

type CreateTable struct {
	Table string
	columns []Column
	Line int 
	Order int
}

type Value struct {
	Kind Kind 
	Literal string
	Line int 
}

type Insert struct {
	Table string
	values []Value
	Line int 
	Order int
}


type Condition struct {
	Left Value 
	Op Kind
	Right Value
}
type Querie struct {
	star bool 
	Column []Column //vide if star == true 
	Table string 
	Where *Condition // could be nil 
	Line int 
	Order int
}
func NewColumn(name string, kind Kind, size int) Column {
    return Column{
        Name: name,
        Type: kind,
        Size: size,
    }
}
func NewProgram(name string) *Program {
    return &Program{
        Name:   name,
        Cstsmt: []CreateTable{},
        Istmt:  []Insert{},
        Qstmt:  []Querie{},
    }
}
func NewValue(kind Kind, literal string, line int) Value {
    return Value{
        Kind:    kind,
        Literal: literal,
        Line:    line,
    }
}