package redovalnica

import "fmt"

// Struct Student predstavlja študenta in njegove podatke
type Student struct {
	Ime     string
	Priimek string
	Ocene   []int
}

// DodajOceno doda oceno študentu s podano vpisno št.
func DodajOceno(studenti map[string]Student, vpisnaStevilka string, ocena int, minOcena, maxOcena int) {
	if ocena > maxOcena || ocena < minOcena {
		fmt.Println("Čudna vrednost za oceno:", ocena)
		return
	}

	//obstaja
	student, ok := studenti[vpisnaStevilka]
	if ok {
		student.Ocene = append(student.Ocene, ocena)
		studenti[vpisnaStevilka] = student
		return
	}

	fmt.Println("Študent z vpisno št. ", vpisnaStevilka, " ne obstaja")
}

// IzpisVsehOcen izpiše vse študente in njihove ocene
func IzpisVsehOcen(studenti map[string]Student) {
	fmt.Println("REDOVALNICA:")
	for vpisna, student := range studenti {
		fmt.Println(vpisna, "-", student.Ime, student.Priimek, ":", student.Ocene)
	}
}

// IzpisiKoncniUspeh izračuna povprečje in izpiše končni uspeh
func IzpisiKoncniUspeh(studenti map[string]Student, stOcen int) {
	for _, student := range studenti {
		avg := povprecje(student, stOcen)

		var uspeh string
		if avg >= 9.0 {
			uspeh = "Odličen študent!"
		} else if avg >= 6.0 {
			uspeh = "Povprečen študent"
		} else {
			uspeh = "Neuspešen študent"
		}

		fmt.Printf("%s %s: povprečna ocena %.2f -> %s\n",
			student.Ime, student.Priimek, avg, uspeh)
	}
}

// pomožna funkcija za računanje povprečja
func povprecje(student Student, stOcen int) float64 {
	if len(student.Ocene) < stOcen {
		return 5.0
	}

	sum := 0
	for _, v := range student.Ocene {
		sum += v
	}
	avg := float64(sum) / float64(len(student.Ocene))
	return avg
}
