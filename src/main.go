package main

import "fmt"

func main() {
	str := `PROGRAMME Universite;
CREATE TABLE Etudiant (
id INTEGER,
nom string[20],
age INTEGER,
moyenne REAL
);
CREATE TABLE Prof (
code INTEGER,
nom string[15]
);
INSERT INTO Etudiant VALUES (1,'benali',21,14.5);
INSERT INTO Etudiant VALUES (2,'hadjmoussa',22,16.0);
INSERT INTO Prof VALUES (10,'kaddour');
FIN`

	l := createLexer(str)
	tks, err := l.splitIntoTokens()
	if err != nil {
		fmt.Println("%w", err)
	}
	p := createParser(tks)
	_, err1,r, y := p.Parse()
	if err1 != nil {
		fmt.Println("%w", err)
	}

	for _,v := range r {
		fmt.Println("error sementic ", v)
	}
	fmt.Println(y)
	
}