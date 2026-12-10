package main

import (
	"fmt"
	"strconv"
)


func (p *Program) woah(k []Token, line int) []string {
    var errors []string

    if len(k) == 0 {
        return errors
    }

    switch k[0].TokenType {

    case TABLECREATINGstmt:

        var crt CreateTable

        crt.Table = k[2].Literal
        crt.Line = line

        for i := 4; i < len(k)-1; {

            var cl Column

            name := k[i].Literal
            i++

            switch k[i].TokenType {

            case TYPEINTstmt:
                cl = NewColumn(name, TYPEINTstmt, 0)
                i++

            case TYPEFLOATstmt:
                cl = NewColumn(name, TYPEFLOATstmt, 0)
                i++

            case TYPESTRINGstmt:
                i++
                i++

                size, err := strconv.Atoi(k[i].Literal)
                if err != nil {
                    errors = append(errors, fmt.Sprintf(
                        "Invalid string size for column '%v' in table '%v'",
                        name, crt.Table,
                    ))
                    break
                }

                i++
                i++

                cl = NewColumn(name, TYPESTRINGstmt, size)

            default:
                errors = append(errors, fmt.Sprintf(
                    "Unknown column type for '%v' in table '%v'",
                    name, crt.Table,
                ))
                return errors
            }

            if ok := crt.isTheColumnAlreadyThere(cl); ok {
                errors = append(errors, fmt.Sprintf(
                    "Duplicated variable name '%v' in table '%v'",
                    cl.Name, crt.Table,
                ))
            }

            crt.columns = append(crt.columns, cl)

            if i < len(k) && k[i].TokenType == COMMA {
                i++
            }
        }

        if ok := p.isAlreadyIn(crt); ok {
            errors = append(errors, fmt.Sprintf(
                "Duplicated table name '%v'",
                crt.Table,
            ))
        }

        crt.Order = len(p.Cstsmt) + len(p.Istmt) + len(p.Qstmt) + 1
        p.Cstsmt = append(p.Cstsmt, crt)

	case INSERTINGstmt:

		var In Insert
		var vals Value

		In.Table = k[2].Literal
		In.Line = line

		tableExists := p.isTheTableThereToInsertTo(In)
		if !tableExists {
			errors = append(errors, fmt.Sprintf(
				"Table '%v' doesn't exist. Create the table before inserting into it.",
				In.Table,
			))
		}
		j := 0
		for i := 5; i <= len(k)-2; i += 2 {

			vals.Kind = k[i].TokenType
			vals.Line = line
			vals.Literal = k[i].Literal

			if tableExists {
				if b, ok := p.isItCompatible(In.Table, vals, j); !ok {
					errors = append(errors, fmt.Sprintf(
						"Type mismatch: expected %v , got %v (%v)",
						b.String(), vals.Kind.String(), vals.Literal,
					))
				}
				if vals.Kind == I_string {
					s := p.isValid(In.Table, vals, j)
					if s < len(vals.Literal)-2 {
						errors = append(errors, fmt.Sprintf(
							"Size mismatch %v only size of %v and you entered %v",
							vals.Literal, s, len(vals.Literal)-2,
						))
					}
				}
			}

			In.values = append(In.values, vals)
			vals = Value{}
			j++
		}

		if tableExists {
			lin := len(In.values)

			if L := p.LenOf(In.Table); L > lin {
				errors = append(errors, fmt.Sprintf(
					"Table '%v' has %v attributes, but you inserted only %v",
					In.Table, L, lin,
				))
			} else if L < lin {
				errors = append(errors, fmt.Sprintf(
					"Table '%v' has %v attributes, but you inserted %v",
					In.Table, L, lin,
				))
			}
		}

		In.Order = len(p.Cstsmt) + len(p.Istmt) + len(p.Qstmt) + 1
		p.Istmt = append(p.Istmt, In)
	}

	return errors
}


func (p *Program) parseSelect(k []Token, line int) {
	var q Querie

	if len(k) < 5 {
		return
	}

	isThereWhere := false

	for i := 4; i < len(k); i++ {
		if k[i].TokenType == WHEREstmt {
			isThereWhere = true
			break
		}
	}

	if isThereWhere {
		var w *Condition
		var v Value

		if k[1].TokenType == STAR {
			q.star = true
			q.Table = k[3].Literal
			q.Column = []Column{}

			w = &Condition{}

			v = NewValue(k[5].TokenType, k[5].Literal, line)
			w.Left = v

			v = NewValue(k[7].TokenType, k[7].Literal, line)
			w.Right = v

			w.Op = k[6].TokenType
			q.Where = w

		} else {
			q.star = false
			q.Table = k[3].Literal
			q.Column = []Column{}

			// TODO: Parse selected columns.
		}

	} else {
		if k[1].TokenType == STAR {
			q.star = true
			q.Table = k[3].Literal
			q.Column = []Column{}
		} else {
			q.star = false
			q.Table = k[3].Literal
			q.Column = []Column{}

			// TODO: Parse selected columns.
		}
	}

	q.Line = line
	q.Order = len(p.Cstsmt) + len(p.Istmt) + len(p.Qstmt) + 1
	p.Qstmt = append(p.Qstmt, q)
}