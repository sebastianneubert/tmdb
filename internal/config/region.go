package config

import (
	"fmt"
	"slices"
	"strings"
)

// countryCodes are the codes of ISO 3166-1 alpha-2, plus XK (Kosovo), which TMDb uses as well.
// Whether TMDb knows streaming providers for a country is not checked here: that list changes,
// and the commands report it when they look up the providers.
var countryCodes = strings.Fields(`
	AD AE AF AG AI AL AM AO AQ AR AS AT AU AW AX AZ BA BB BD BE BF BG BH BI BJ BL BM BN BO BQ BR BS
	BT BV BW BY BZ CA CC CD CF CG CH CI CK CL CM CN CO CR CU CV CW CX CY CZ DE DJ DK DM DO DZ EC EE
	EG EH ER ES ET FI FJ FK FM FO FR GA GB GD GE GF GG GH GI GL GM GN GP GQ GR GS GT GU GW GY HK HM
	HN HR HT HU ID IE IL IM IN IO IQ IR IS IT JE JM JO JP KE KG KH KI KM KN KP KR KW KY KZ LA LB LC
	LI LK LR LS LT LU LV LY MA MC MD ME MF MG MH MK ML MM MN MO MP MQ MR MS MT MU MV MW MX MY MZ NA
	NC NE NF NG NI NL NO NP NR NU NZ OM PA PE PF PG PH PK PL PM PN PR PS PT PW PY QA RE RO RS RU RW
	SA SB SC SD SE SG SH SI SJ SK SL SM SN SO SR SS ST SV SX SY SZ TC TD TF TG TH TJ TK TL TM TN TO
	TR TT TV TW TZ UA UG UM US UY UZ VA VC VE VG VI VN VU WF WS XK YE YT ZA ZM ZW
`)

// CheckRegion returns an error if the region is not a country code (DE).
func CheckRegion(region string) error {
	code := strings.ToUpper(strings.TrimSpace(region))
	if code == "UK" {
		return fmt.Errorf("invalid region %q, use GB for the United Kingdom", region)
	}
	if !slices.Contains(countryCodes, code) {
		return fmt.Errorf("invalid region %q, use a country code like DE, see `tmdb config regions`", region)
	}
	return nil
}
