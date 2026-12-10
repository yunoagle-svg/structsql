package main

func (p Program)isAlreadyIn(crt CreateTable) bool {
	for _, val := range p.Cstsmt {
		if val.Table == crt.Table {
			return true
		}
	}
	return false
}
func (c CreateTable) isTheColumnAlreadyThere(cl Column) bool {
	for _, val := range c.columns {

		if val.Name == cl.Name {
			return true
		}
	} 
	return false
}
func (p Program)I_isItAlreadyThere(In Insert) bool {
	for _, val := range p.Istmt {
		if val.Table == In.Table {
			return true
		}
	}
	return false
}

/*func (p Program) CompatibleType(In Insert) error{

	for i := 0; i < len(p.Cstsmt); i++ {
		if p.Cstsmt[i].Table == In.Table {
			for j := 0; j < len(p.Cstsmt[i].columns); i++ {
				if p.Cstsmt[i].columns[i].Type == NUMBER_INT {

				}
			}
		}
	}
	return nil
}*/
func (p Program)isTheTableThereToInsertTo(In Insert) bool{
	for _, val := range p.Cstsmt {
		if val.Table == In.Table {
			return true
		}
	}
	return false
}

func (p Program) LenOf(str string) int{
	for _, value := range p.Cstsmt {
		if value.Table == str {
			return len(value.columns)
		}
	}
	return -1
}
func (p Program) isItCompatible(str string, v Value, i int) (Kind, bool) {
    for _, val := range p.Cstsmt {
        if val.Table == str {
            if i < 0 || i >= len(val.columns) {
                return 0, false
            }

            expected := val.columns[i].Type

            switch expected {
            case TYPEINTstmt:
                return expected, v.Kind == NUMBER_INT

            case TYPEFLOATstmt:
                return expected, v.Kind == NUMBER_REAL

            case TYPESTRINGstmt:
                return expected, v.Kind == I_string
            }
        }
    }

    return 0, false
}

func (p Program) isValid(str string, v Value, i int) int {
	for _, val := range p.Cstsmt {
		if val.Table == str {
			return val.columns[i].Size
		}
	}
	return -1
}