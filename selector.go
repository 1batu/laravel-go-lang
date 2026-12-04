package lang

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	conditionRe      = regexp.MustCompile(`(?s)^\s*[\{\[]\s*([-?\d|*,\.*]*)\s*[\}\]](.*)`)
	stripConditionRe = regexp.MustCompile(`^\s*[\{\[]\s*[-?\d|*,\.*]*\s*[\}\]]`)
)

// choose selects the appropriate plural segment from line for number and
// locale, matching Laravel's MessageSelector::choose.
func choose(line string, number int, locale string) string {
	segments := strings.Split(line, "|")

	if value, ok := extractSegment(segments, number); ok {
		return strings.TrimSpace(value)
	}

	stripped := stripConditions(segments)
	pluralIndex := getPluralIndex(locale, number)

	if len(stripped) == 1 || pluralIndex < 0 || pluralIndex >= len(stripped) {
		return stripped[0]
	}

	return stripped[pluralIndex]
}

func extractSegment(segments []string, number int) (string, bool) {
	for _, part := range segments {
		if value, ok := extractFromString(part, number); ok {
			return value, true
		}
	}

	return "", false
}

// extractFromString matches an inline condition such as {0}, {1}, [2,*], or
// {2,5} at the start of part, matching Laravel's MessageSelector::extractFromString.
func extractFromString(part string, number int) (string, bool) {
	matches := conditionRe.FindStringSubmatch(part)
	if len(matches) != 3 {
		return "", false
	}

	condition := matches[1]
	value := matches[2]

	if strings.Contains(condition, ",") {
		fromStr, toStr, _ := strings.Cut(condition, ",")
		fromStr = strings.TrimSpace(fromStr)
		toStr = strings.TrimSpace(toStr)

		switch {
		case fromStr == "*" && toStr == "*":
			return value, true
		case toStr == "*":
			if from, err := strconv.ParseFloat(fromStr, 64); err == nil && float64(number) >= from {
				return value, true
			}
		case fromStr == "*":
			if to, err := strconv.ParseFloat(toStr, 64); err == nil && float64(number) <= to {
				return value, true
			}
		default:
			from, errFrom := strconv.ParseFloat(fromStr, 64)
			to, errTo := strconv.ParseFloat(toStr, 64)
			if errFrom == nil && errTo == nil && float64(number) >= from && float64(number) <= to {
				return value, true
			}
		}

		return "", false
	}

	if target, err := strconv.ParseFloat(strings.TrimSpace(condition), 64); err == nil && float64(number) == target {
		return value, true
	}

	return "", false
}

func stripConditions(segments []string) []string {
	stripped := make([]string, len(segments))
	for i, part := range segments {
		stripped[i] = stripConditionRe.ReplaceAllString(part, "")
	}

	return stripped
}

// getPluralIndex returns the plural form index for locale and number,
// ported directly from Laravel's Illuminate\Translation\MessageSelector::getPluralIndex.
func getPluralIndex(locale string, number int) int {
	if number < 0 {
		number = -number
	}

	switch locale {
	case "az", "az_AZ",
		"bo", "bo_CN", "bo_IN",
		"dz", "dz_BT",
		"id", "id_ID",
		"ja", "ja_JP",
		"jv",
		"ka", "ka_GE",
		"km", "km_KH",
		"kn", "kn_IN",
		"ko", "ko_KR",
		"ms", "ms_MY",
		"th", "th_TH",
		"tr", "tr_CY", "tr_TR",
		"vi", "vi_VN",
		"zh", "zh_CN", "zh_HK", "zh_SG", "zh_TW":
		return 0

	case "af", "af_ZA",
		"bn", "bn_BD", "bn_IN",
		"bg", "bg_BG",
		"ca", "ca_AD", "ca_ES", "ca_FR", "ca_IT",
		"da", "da_DK",
		"de", "de_AT", "de_BE", "de_CH", "de_DE", "de_LI", "de_LU",
		"el", "el_CY", "el_GR",
		"en", "en_AG", "en_AU", "en_BW", "en_CA", "en_DK", "en_GB", "en_HK",
		"en_IE", "en_IN", "en_NG", "en_NZ", "en_PH", "en_SG", "en_US", "en_ZA",
		"en_ZM", "en_ZW",
		"eo", "eo_US",
		"es", "es_AR", "es_BO", "es_CL", "es_CO", "es_CR", "es_CU", "es_DO",
		"es_EC", "es_ES", "es_GT", "es_HN", "es_MX", "es_NI", "es_PA", "es_PE",
		"es_PR", "es_PY", "es_SV", "es_US", "es_UY", "es_VE",
		"et", "et_EE",
		"eu", "eu_ES", "eu_FR",
		"fa", "fa_IR",
		"fi", "fi_FI",
		"fo", "fo_FO",
		"fur", "fur_IT",
		"fy", "fy_DE", "fy_NL",
		"gl", "gl_ES",
		"gu", "gu_IN",
		"ha", "ha_NG",
		"he", "he_IL",
		"hu", "hu_HU",
		"is", "is_IS",
		"it", "it_CH", "it_IT",
		"ku", "ku_TR",
		"lb", "lb_LU",
		"ml", "ml_IN",
		"mn", "mn_MN",
		"mr", "mr_IN",
		"nah",
		"nb", "nb_NO",
		"ne", "ne_NP",
		"nl", "nl_AW", "nl_BE", "nl_NL",
		"nn", "nn_NO",
		"no",
		"om", "om_ET", "om_KE",
		"or", "or_IN",
		"pa", "pa_IN", "pa_PK",
		"pap", "pap_AN", "pap_AW", "pap_CW",
		"ps", "ps_AF",
		"pt", "pt_BR", "pt_PT",
		"so", "so_DJ", "so_ET", "so_KE", "so_SO",
		"sq", "sq_AL", "sq_MK",
		"sv", "sv_FI", "sv_SE",
		"sw", "sw_KE", "sw_TZ",
		"ta", "ta_IN", "ta_LK",
		"te", "te_IN",
		"tk", "tk_TM",
		"ur", "ur_IN", "ur_PK",
		"zu", "zu_ZA":
		if number == 1 {
			return 0
		}
		return 1

	case "am", "am_ET",
		"bh",
		"fil", "fil_PH",
		"fr", "fr_BE", "fr_CA", "fr_CH", "fr_FR", "fr_LU",
		"gun",
		"hi", "hi_IN",
		"hy", "hy_AM",
		"ln", "ln_CD",
		"mg", "mg_MG",
		"nso", "nso_ZA",
		"ti", "ti_ER", "ti_ET",
		"wa", "wa_BE",
		"xbr":
		if number == 0 || number == 1 {
			return 0
		}
		return 1

	case "be", "be_BY",
		"bs", "bs_BA",
		"hr", "hr_HR",
		"ru", "ru_RU", "ru_UA",
		"sr", "sr_ME", "sr_RS",
		"uk", "uk_UA":
		if number%10 == 1 && number%100 != 11 {
			return 0
		}
		if number%10 >= 2 && number%10 <= 4 && (number%100 < 10 || number%100 >= 20) {
			return 1
		}
		return 2

	case "cs", "cs_CZ",
		"sk", "sk_SK":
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

	case "ar", "ar_AE", "ar_BH", "ar_DZ", "ar_EG", "ar_IN", "ar_IQ", "ar_JO",
		"ar_KW", "ar_LB", "ar_LY", "ar_MA", "ar_OM", "ar_QA", "ar_SA", "ar_SD",
		"ar_SS", "ar_SY", "ar_TN", "ar_YE":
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
