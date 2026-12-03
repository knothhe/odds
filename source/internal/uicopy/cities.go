package uicopy

import "strings"

// cities names the cities of the world clock by time zone identifier. The
// widget's widgets/WorldClock/Cities.xcstrings holds the same names; a
// test keeps them equal.
var cities = map[string]message{
	"Africa/Cairo":                   {"Cairo", "开罗"},
	"Africa/Johannesburg":            {"Johannesburg", "约翰内斯堡"},
	"Africa/Lagos":                   {"Lagos", "拉各斯"},
	"Africa/Nairobi":                 {"Nairobi", "内罗毕"},
	"America/Anchorage":              {"Anchorage", "安克雷奇"},
	"America/Argentina/Buenos_Aires": {"Buenos Aires", "布宜诺斯艾利斯"},
	"America/Bogota":                 {"Bogota", "波哥大"},
	"America/Chicago":                {"Chicago", "芝加哥"},
	"America/Denver":                 {"Denver", "丹佛"},
	"America/Halifax":                {"Halifax", "哈利法克斯"},
	"America/Lima":                   {"Lima", "利马"},
	"America/Los_Angeles":            {"Los Angeles", "洛杉矶"},
	"America/Mexico_City":            {"Mexico City", "墨西哥城"},
	"America/New_York":               {"New York", "纽约"},
	"America/Phoenix":                {"Phoenix", "菲尼克斯"},
	"America/Santiago":               {"Santiago", "圣地亚哥"},
	"America/Sao_Paulo":              {"Sao Paulo", "圣保罗"},
	"America/Toronto":                {"Toronto", "多伦多"},
	"America/Vancouver":              {"Vancouver", "温哥华"},
	"Asia/Bangkok":                   {"Bangkok", "曼谷"},
	"Asia/Dhaka":                     {"Dhaka", "达卡"},
	"Asia/Dubai":                     {"Dubai", "迪拜"},
	"Asia/Ho_Chi_Minh":               {"Ho Chi Minh", "胡志明市"},
	"Asia/Hong_Kong":                 {"Hong Kong", "香港"},
	"Asia/Jakarta":                   {"Jakarta", "雅加达"},
	"Asia/Jerusalem":                 {"Jerusalem", "耶路撒冷"},
	"Asia/Karachi":                   {"Karachi", "卡拉奇"},
	"Asia/Kathmandu":                 {"Kathmandu", "加德满都"},
	"Asia/Kolkata":                   {"Kolkata", "加尔各答"},
	"Asia/Kuala_Lumpur":              {"Kuala Lumpur", "吉隆坡"},
	"Asia/Manila":                    {"Manila", "马尼拉"},
	"Asia/Riyadh":                    {"Riyadh", "利雅得"},
	"Asia/Seoul":                     {"Seoul", "首尔"},
	"Asia/Shanghai":                  {"Shanghai", "上海"},
	"Asia/Singapore":                 {"Singapore", "新加坡"},
	"Asia/Taipei":                    {"Taipei", "台北"},
	"Asia/Tehran":                    {"Tehran", "德黑兰"},
	"Asia/Tokyo":                     {"Tokyo", "东京"},
	"Asia/Urumqi":                    {"Urumqi", "乌鲁木齐"},
	"Asia/Yangon":                    {"Yangon", "仰光"},
	"Atlantic/Reykjavik":             {"Reykjavik", "雷克雅未克"},
	"Australia/Adelaide":             {"Adelaide", "阿德莱德"},
	"Australia/Brisbane":             {"Brisbane", "布里斯班"},
	"Australia/Melbourne":            {"Melbourne", "墨尔本"},
	"Australia/Perth":                {"Perth", "珀斯"},
	"Australia/Sydney":               {"Sydney", "悉尼"},
	"Europe/Amsterdam":               {"Amsterdam", "阿姆斯特丹"},
	"Europe/Athens":                  {"Athens", "雅典"},
	"Europe/Berlin":                  {"Berlin", "柏林"},
	"Europe/Brussels":                {"Brussels", "布鲁塞尔"},
	"Europe/Copenhagen":              {"Copenhagen", "哥本哈根"},
	"Europe/Dublin":                  {"Dublin", "都柏林"},
	"Europe/Helsinki":                {"Helsinki", "赫尔辛基"},
	"Europe/Istanbul":                {"Istanbul", "伊斯坦布尔"},
	"Europe/Lisbon":                  {"Lisbon", "里斯本"},
	"Europe/London":                  {"London", "伦敦"},
	"Europe/Madrid":                  {"Madrid", "马德里"},
	"Europe/Moscow":                  {"Moscow", "莫斯科"},
	"Europe/Oslo":                    {"Oslo", "奥斯陆"},
	"Europe/Paris":                   {"Paris", "巴黎"},
	"Europe/Prague":                  {"Prague", "布拉格"},
	"Europe/Rome":                    {"Rome", "罗马"},
	"Europe/Stockholm":               {"Stockholm", "斯德哥尔摩"},
	"Europe/Vienna":                  {"Vienna", "维也纳"},
	"Europe/Warsaw":                  {"Warsaw", "华沙"},
	"Europe/Zurich":                  {"Zurich", "苏黎世"},
	"Pacific/Auckland":               {"Auckland", "奥克兰"},
	"Pacific/Honolulu":               {"Honolulu", "檀香山"},
	"UTC":                            {"UTC", "UTC"},
}

// City names a time zone's city: a translated name for the cities above,
// otherwise the city part of the identifier.
func City(zone string) string {
	if m, ok := cities[zone]; ok {
		return m.text()
	}
	return strings.ReplaceAll(zone[strings.LastIndex(zone, "/")+1:], "_", " ")
}

// CityNames returns the English and Chinese name of a listed city.
func CityNames(zone string) (en, zh string, ok bool) {
	m, ok := cities[zone]
	return m.en, m.zh, ok
}
