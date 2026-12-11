package main

import "fmt"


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

func (p Program) isTheTableThereToQuerieTo(Q Querie) bool {
	for _, val := range p.Cstsmt {
		if val.Table == Q.Table {
			return true
		}
	}
	return false
}
func (p Program) indexOfTable(str string) int {
	for i, val := range p.Cstsmt {
		if val.Table == str {
			return i
		}
	}
	return -1
}

func (p Program) missingColumns(cl []Column, table string) []string {
	var missing []string

	idx := p.indexOfTable(table)
	if idx == -1 {
		return missing
	}

	for _, val := range cl {
		if _, ok := p.Cstsmt[idx].doesItExist(val.Name); !ok {
			missing = append(missing, val.Name)
		}
	}
	return missing
}

func (c CreateTable) doesItExist(str string) (Kind ,bool) {
	for _, val := range c.columns {
		if val.Name == str {
			return val.Type, true
		}
	}
	return 0, false
}


func (p Program) checkWhere(q Querie, line int) []string {
	var errs []string
	if q.Where == nil {
		return errs
	}
	idx := p.indexOfTable(q.Table)
	if idx == -1 {
		return errs
	}
	tbl := p.Cstsmt[idx]
	w := q.Where

	if w.Left.Kind != IDEN {
		errs = append(errs, fmt.Sprintf(
			"The left side of the WHERE must be a column, got %v (%v). line : %v (in the where scope)",
			w.Left.Kind.String(), w.Left.Literal, line,
		))
		return errs
	}

	resolve := func(v Value) (Kind, bool) {
		switch v.Kind {
		case IDEN:
			t, ok := tbl.doesItExist(v.Literal)
			if !ok {
				errs = append(errs, fmt.Sprintf(
					"IDEN or Column '%v' doesn't exist. line : %v (in the where scope)",
					v.Literal, line,
				))
				return 0, false
			}
			return t, true
		case NUMBER_INT:
			return TYPEINTstmt, true
		case NUMBER_REAL:
			return TYPEFLOATstmt, true
		case I_string:
			return TYPESTRINGstmt, true
		}
		return 0, false
	}

	lt, lok := resolve(w.Left)
	rt, rok := resolve(w.Right)
	if !lok || !rok {
		return errs
	}

	if lt != rt && !(lt == TYPEFLOATstmt && rt == TYPEINTstmt) {
		errs = append(errs, fmt.Sprintf(
			"Type mismatch in WHERE: '%v' is %v but is compared with %v (%v). line : %v",
			w.Left.Literal, lt.String(), w.Right.Kind.String(), w.Right.Literal, line,
		))
		return errs
	}

	if lt == TYPESTRINGstmt && w.Op != EQUAL && w.Op != NOT_EQUAL {
		errs = append(errs, fmt.Sprintf(
			"Strings can only be compared with = or !=, got %v. line : %v (in the where scope)",
			w.Op.String(), line,
		))
	}
	return errs
}