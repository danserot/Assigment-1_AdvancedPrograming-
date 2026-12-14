package main

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)
const MinLenght, StrongLenght = 6,12 

func Check(password string) (score int, level, missing string){
	missing = "lowercase, uppercase, digit, symbol, 12+ characters "
    var hasLower , hasUpper , hasDigit , hasSymbol ,hasStrongLenght bool
	if ( utf8.RuneCountInString(password) <= MinLenght){
		score = 0 ;
		level = "too short";
		missing = "-"
		
	fmt.Printf("%q\tscore=%d\t%s\tmissing: %s\n", password, score, level, missing)		
	return
	}
	if  (utf8.RuneCountInString(password) >= StrongLenght){
		strings.ReplaceAll(missing, "12+ characters" , "") 
		hasStrongLenght = true 
		if (!hasStrongLenght){
		score++}


	}

	for _, letter := range password{
		switch {
		case unicode.IsLower(letter):
			missing=strings.ReplaceAll(missing, "lowercase," , "") 
			if (!hasLower){
				score++ 
			}
			hasLower =true 


        case unicode.IsUpper(letter):
			missing=strings.ReplaceAll(missing, "uppercase," , "") 
			if (!hasUpper){
				score++ 
			}
			hasUpper =true

        case unicode.IsDigit(letter):
			missing=strings.ReplaceAll(missing, "digit," , "") 
			if (!hasDigit){
				score++ 
			}
			hasDigit =true 
        case unicode.IsPunct(letter) || unicode.IsSymbol(letter):
			missing=strings.ReplaceAll(missing, "symbol," , "") 
			if (!hasSymbol){
				score++ 
			}
			hasSymbol =true 
        }
	}
	switch(score) {
		case 1 :
			level = "weak" 
		case 2:
			level = "weak"
		case 3 :
			level = "medium" 
		case 4:
			level = "strong"
		case 5 :
			level = "very Strong" 
	}
	missing = strings.TrimSpace(missing)
	if missing == "" {
   		 missing = "-"
	}



	fmt.Printf("%q\tscore=%d\t%s\tmissing: %s\n", password, score, level, missing)		
	return 
}


func main() {
	var password string 

	fmt.Scanln(&password) 
	Check(password) 
}