package lang

import "testing"

// TestGetPluralIndex matches Illuminate\Translation\MessageSelector::getPluralIndex
// for one locale from each plural group, a regional variant of that locale,
// and the boundary counts Laravel's rules care about.
func TestGetPluralIndex(t *testing.T) {
	locales := []string{
		"en", "en_US",
		"is", "is_IS",
		"tr", "tr_TR",
		"fr", "fr_FR",
		"ru", "ru_RU",
		"pl", "pl_PL",
		"cs", "cs_CZ",
		"ar", "ar_SA",
		"ga", "ga_IE",
		"lt", "lt_LT",
		"sl", "sl_SI",
		"mk", "mk_MK",
		"mt", "mt_MT",
		"ro", "ro_RO",
		"lv", "lv_LV",
		"cy", "cy_GB",
		"xx",
	}
	// 4, 8, and 12 sit on extra rule edges (Czech/Polish teens, Welsh 8).
	// Negatives must follow the same index as their absolute value.
	numbers := []int{0, 1, 2, 3, 4, 5, 8, 11, 12, 21, 22, 25, 101, 111, -1}

	for _, locale := range locales {
		for _, number := range numbers {
			want := laravelPluralIndex(locale, number)
			if got := getPluralIndex(locale, number); got != want {
				t.Errorf("getPluralIndex(%q, %d) = %d, want %d", locale, number, got, want)
			}
		}
	}
}

// laravelPluralIndex is MessageSelector::getPluralIndex transcribed from the
// PHP rules. It is the expected value for TestGetPluralIndex, not a call into
// the package under test.
func laravelPluralIndex(locale string, number int) int {
	if number < 0 {
		number = -number
	}

	switch locale {
	case "tr", "tr_TR":
		return 0

	case "en", "en_US", "is", "is_IS":
		if number == 1 {
			return 0
		}
		return 1

	case "fr", "fr_FR":
		if number == 0 || number == 1 {
			return 0
		}
		return 1

	case "ru", "ru_RU":
		if number%10 == 1 && number%100 != 11 {
			return 0
		}
		if number%10 >= 2 && number%10 <= 4 && (number%100 < 10 || number%100 >= 20) {
			return 1
		}
		return 2

	case "cs", "cs_CZ":
		if number == 1 {
			return 0
		}
		if number >= 2 && number <= 4 {
			return 1
		}
		return 2

	case "ga", "ga_IE":
		if number == 1 {
			return 0
		}
		if number == 2 {
			return 1
		}
		return 2

	case "lt", "lt_LT":
		if number%10 == 1 && number%100 != 11 {
			return 0
		}
		if number%10 >= 2 && (number%100 < 10 || number%100 >= 20) {
			return 1
		}
		return 2

	case "sl", "sl_SI":
		switch number % 100 {
		case 1:
			return 0
		case 2:
			return 1
		case 3, 4:
			return 2
		default:
			return 3
		}

	case "mk", "mk_MK":
		if number%10 == 1 {
			return 0
		}
		return 1

	case "mt", "mt_MT":
		if number == 1 {
			return 0
		}
		if number == 0 || (number%100 > 1 && number%100 < 11) {
			return 1
		}
		if number%100 > 10 && number%100 < 20 {
			return 2
		}
		return 3

	case "lv", "lv_LV":
		if number == 0 {
			return 0
		}
		if number%10 == 1 && number%100 != 11 {
			return 1
		}
		return 2

	case "pl", "pl_PL":
		if number == 1 {
			return 0
		}
		if number%10 >= 2 && number%10 <= 4 && (number%100 < 12 || number%100 > 14) {
			return 1
		}
		return 2

	case "cy", "cy_GB":
		switch number {
		case 1:
			return 0
		case 2:
			return 1
		case 8, 11:
			return 2
		default:
			return 3
		}

	case "ro", "ro_RO":
		if number == 1 {
			return 0
		}
		if number == 0 || (number%100 > 0 && number%100 < 20) {
			return 1
		}
		return 2

	case "ar", "ar_SA":
		switch {
		case number == 0:
			return 0
		case number == 1:
			return 1
		case number == 2:
			return 2
		case number%100 >= 3 && number%100 <= 10:
			return 3
		case number%100 >= 11 && number%100 <= 99:
			return 4
		default:
			return 5
		}

	default:
		return 0
	}
}
