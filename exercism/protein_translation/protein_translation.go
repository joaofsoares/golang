package protein_translation

import (
	"errors"
)

var ErrStop = errors.New("Stopped")
var ErrInvalidBase = errors.New("Invalid Codon")

func FromRNA(rna string) ([]string, error) {
	answer := make([]string, 0)

	initStr := 0
	endStr := initStr + 3

	endRna := len(rna)

	for initStr < endRna {
		if (initStr + 2) > endRna {
			return answer, ErrInvalidBase
		}

		codon := rna[initStr:endStr]

		codonName, err := FromCodon(codon)
		if err != nil && err == ErrStop {
			return answer, nil
		}

		if err != nil {
			return nil, err
		}

		answer = append(answer, codonName)

		initStr += 3
		endStr = initStr + 3
	}

	return answer, nil
}

func FromCodon(codon string) (string, error) {
	var str string

	switch codon {
	case "AUG":
		str = "Methionine"
	case "UUU", "UUC":
		str = "Phenylalanine"
	case "UUA", "UUG":
		str = "Leucine"
	case "UCU", "UCC", "UCA", "UCG":
		str = "Serine"
	case "UAU", "UAC":
		str = "Tyrosine"
	case "UGU", "UGC":
		str = "Cysteine"
	case "UGG":
		str = "Tryptophan"
	case "UAA", "UAG", "UGA":
		return "", ErrStop
	default:
		return "", ErrInvalidBase
	}

	return str, nil
}
