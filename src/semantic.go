// Semantic checks: table declared before use, attributes exist, value types compatible, correct value count in INSERT, valid WHERE condition.
package main

/*
import "fmt"

func (p Program)C_ifDublicated(v CreateTable) bool {
	i := 1
	for _, value := range p.Cstsmt {
		if i == 1 {
			i++
			continue
		}
		if value.Table == v.Table {
			return false
		}
	}
	return true
}
/*func (c Column) ifDublicated(value Column) {
	for _, val := range
}
func (p Program) C_ifDublicatedColumn() bool {
	for _, value := range p.Cstsmt{
		for _, v := range value.columns {

		}
	}
}*/
/*
func (p Program)checkTheCreate() error {
	for _, value := range p.Cstsmt {
		if ok := p.C_ifDublicated(value); !ok {
			return fmt.Errorf("depulicated table declaration '' %v '' ", value.Table)
		}
	}
	return nil
}

*/