// Walks the AST and emits a C program (generated/out.c) that creates/appends/reads the .dat files for CREATE, INSERT and SELECT.
package main

import (
	"fmt"
	"strconv"
)


func (p Program) writeTheCode(k []Token) (string, string) {
    if len(k) == 0 {
        return "", ""
    }
    str := ""
    str1 := ""
    switch k[0].TokenType {
    case TABLECREATINGstmt:
        str += p.writeCreateFile(k)
        str1 += fmt.Sprintf("    CreateFile%v(\"%v.dat\");\n", k[2].Literal, k[2].Literal)
	case INSERTINGstmt:
        str, str1 = p.Insert(k)
    }


    return str , str1
}

func (p Program) writeCreateFile(k []Token) string {
	str := fmt.Sprintf("typedef struct %v {\n", k[2].Literal);
	for i := 4; i < len(k)-1; {


            name := k[i].Literal
            i++
            switch k[i].TokenType {
            case TYPEINTstmt:
				str += fmt.Sprintf("   int %v;\n", name);
                i++

            case TYPEFLOATstmt:
                str += fmt.Sprintf("   float %v;\n", name);
                i++

            case TYPESTRINGstmt:
                i++
                i++

                size, _ := strconv.Atoi(k[i].Literal)
				str += fmt.Sprintf("   char %v[%v];\n", name, size);
                i++
                i++
			}
            if i < len(k) && k[i].TokenType == COMMA {
                i++
            }
	}
	str += fmt.Sprintf("}%v;\n", k[2].Literal)

    return str + fmt.Sprintf(
		
        "\nvoid CreateFile%v(char %v[]) {\n"+
            "    FILE *f = fopen(%v, \"a+b\");\n"+
            "    fclose(f);\n"+
            "}\n",
        k[2].Literal,
        k[2].Literal[0:2],
        k[2].Literal[0:2],
    )
}
func (p Program) Insert(k []Token) (string, string) {

	s := k[2].Literal
	idx := p.indexOfTable(s)
	if idx == -1 {
		return "", ""
	}
	call := fmt.Sprintf("    fillup%v(", s)
	for i := 5; i <= len(k)-2; i += 2 {
		v3 := k[i].Literal
		if i > 5 {
			call += ", "
		}
		if k[i].TokenType == I_string {
			v3 = "\"" + v3[1:len(v3)-1] + "\""
		}
		call += v3
	}
	call += ");\n"

	for _, v := range p.Istmt[:len(p.Istmt)-1] {
		if v.Table == s {
			return "", call
		}
	}

	str1 := fmt.Sprintf("\n%v fillup%v(", s, s)
	str := ""
	strfinal := ""
	for j, c := range p.Cstsmt[idx].columns {
		if j > 0 {
			str1 += ", "
		}
		switch c.Type {
		case TYPEINTstmt:
			str1 += fmt.Sprintf("int %v", c.Name)
		case TYPEFLOATstmt:
			str1 += fmt.Sprintf("float %v", c.Name)
		case TYPESTRINGstmt:
			str1 += fmt.Sprintf("char %v[]", c.Name)
			strfinal += fmt.Sprintf("    strcpy(%v.%v, %v);\n", s[0:3], c.Name, c.Name)
			continue
		}
		if str != "" {
			str += ", "
		}
		str += fmt.Sprintf(".%v = %v", c.Name, c.Name)
	}
	if str == "" {
		str = "0"
	}
	str = fmt.Sprintf("    %v %v = { %v };\n", s, s[0:3], str)
	return str1 + ") {\n" + str + strfinal + fmt.Sprintf(
		"    FILE *f = fopen(\"%v.dat\", \"a+b\");\n"+
			"    fwrite(&%v, sizeof(%v), 1, f);\n"+
			"    fclose(f);\n"+
			"    return %v;\n"+
			"}\n",
		s, s[0:3], s[0:3], s[0:3]), call
}