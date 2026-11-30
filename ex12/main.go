package main

import "fmt"

type FullName struct {
	FirstName string
	LastName  string
}

// TODO: declare a structure for birth date
type BirthDate struct {
	Day   int
	Month int
	Year  int
}
type Profile struct {
	// TODO: embed full name and birth date information
	FullName         FullName
	BirthDate        BirthDate
	NumberOfSiblings byte
	ZodiacSign       rune
}

func main() {
	var me = Profile{
		// TODO: set name and birth date information
		FullName: FullName{
			FirstName: "Abeh",
			LastName:  "Abeh",
		},
		BirthDate: BirthDate{
			Day:   22,
			Month: 06,
			Year:  2005,
		},
		NumberOfSiblings: 4,   // TODO: adjust
		ZodiacSign:       'T', // TODO: adjusts
	}
	fmt.Println(me)

	fmt.Println("Siblings Before:", me.NumberOfSiblings)
	// TODO: imagine, you get a little brother or sister
	me.NumberOfSiblings++
	fmt.Println("Siblings After:", me.NumberOfSiblings)
}
