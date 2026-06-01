package shared

import (
	"encoding/json"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/texttheater/golang-levenshtein/levenshtein"
)

func StructToMap(obj interface{}) (map[string]interface{}, error) {
	data, err := json.Marshal(obj)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	err = json.Unmarshal(data, &result)
	if err != nil {
		return nil, err
	}

	return result, nil
}

func ParseDate(value string) *time.Time {
	layouts := []string{
		"01/02/2006",
		"01-02-2006",
	}

	for _, layout := range layouts {
		if t, err := time.Parse(layout, value); err == nil {
			date := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
			return &date
		}
	}
	return nil
}

var datePattern = regexp.MustCompile(`(\d{1,2})[\\/\-](\d{1,2})[\\/\-](\d{2,4})(?:[ T](\d{1,2}):(\d{2})(?::(\d{2}))?(?: ?(AM|PM))?)?|(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2}):(\d{2})Z?`)

func ParseDateTime(value string) *time.Time {
	if value == "" {
		return nil
	}

	matches := datePattern.FindStringSubmatch(value)
	if matches == nil {
		return nil
	}

	var year, month, day, hour, minute, second int

	if matches[8] != "" {
		year, _ = strconv.Atoi(matches[8])
		month, _ = strconv.Atoi(matches[9])
		day, _ = strconv.Atoi(matches[10])
		hour, _ = strconv.Atoi(matches[11])
		minute, _ = strconv.Atoi(matches[12])
		second, _ = strconv.Atoi(matches[13])
	} else {
		month, _ = strconv.Atoi(matches[1])
		day, _ = strconv.Atoi(matches[2])
		year, _ = strconv.Atoi(matches[3])
		hour, _ = strconv.Atoi(matches[4])
		minute, _ = strconv.Atoi(matches[5])
		second, _ = strconv.Atoi(matches[6])

		if matches[7] == "PM" && hour < 12 {
			hour += 12
		} else if matches[7] == "AM" && hour == 12 {
			hour = 0
		}

		if year < 100 {
			year += 2000
		}
	}

	t := time.Date(year, time.Month(month), day, hour, minute, second, 0, time.UTC)
	return &t
}

func ParseInt(s string) int {
	ci := 0
	if s != "" {
		ci, _ = strconv.Atoi(s)
	}
	return ci
}

func ParseFloat(s string) float64 {
	cf := 0.0
	if s != "" {
		cf, _ = strconv.ParseFloat(s, 64)
	}
	return cf
}

func IsFieldEmptyOrMissing(obj interface{}, fieldName string) bool {
	v := reflect.ValueOf(obj)

	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	if v.Kind() != reflect.Struct {
		return true
	}

	field := v.FieldByName(fieldName)

	if !field.IsValid() {
		return true
	}

	switch field.Kind() {
	case reflect.String:
		return field.String() == ""
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return field.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return field.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return field.Float() == 0
	case reflect.Bool:
		return !field.Bool()
	case reflect.Slice, reflect.Map, reflect.Array:
		return field.Len() == 0
	case reflect.Interface, reflect.Ptr:
		return field.IsNil()
	default:
		return reflect.DeepEqual(field.Interface(), reflect.Zero(field.Type()).Interface())
	}
}

func AreMatching(text1, text2 string) bool {
	clean1 := CleanString(text1)
	clean2 := CleanString(text2)
	distance := levenshtein.DistanceForStrings([]rune(clean1), []rune(clean2), levenshtein.DefaultOptions)
	maxLen := max(len(clean1), len(clean2))
	similarity := 1 - float64(distance)/float64(maxLen)
	return similarity >= 0.75
}

func CleanString(s string) string {
	reg := regexp.MustCompile(`[^a-zA-Z0-9]+`)
	return strings.ToLower(reg.ReplaceAllString(s, ""))
}

func GetMax(a, b int) int {
	if a > b {
		return a
	}
	return b
}
