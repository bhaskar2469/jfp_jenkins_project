package shared

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

type JsonCustomTime struct {
	time.Time
}

func (ct *JsonCustomTime) UnmarshalJSON(b []byte) error {
	s := string(b)
	if s == "null" || s == `""` {
		ct.Time = time.Time{}
		return nil
	}

	// Remove quotes if they exist
	if s[0] == '"' && s[len(s)-1] == '"' {
		s = s[1 : len(s)-1]
	}

	parsedTime := ParseDateTime(s)
	if parsedTime == nil {
		return fmt.Errorf("failed to parse time: %s", s)
	}

	ct.Time = *parsedTime
	return nil
}

type JsonCustomBool bool

func (cb *JsonCustomBool) UnmarshalJSON(b []byte) error {
	s := strings.ToLower(string(b))
	if s == "\"true\"" || s == "true" {
		*cb = true
	} else if s == "\"false\"" || s == "false" {
		*cb = false
	} else {
		return fmt.Errorf("boolean unmarshal error: invalid input %s", s)
	}
	return nil
}

type JsonCustomFloat float64

func (cf *JsonCustomFloat) UnmarshalJSON(b []byte) error {
	s := string(b)
	if s == "null" || s == `""` || s == "" {
		*cf = 0
		return nil
	}
	if s[0] == '"' && s[len(s)-1] == '"' {
		s = s[1 : len(s)-1]
	}
	value, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return err
	}
	*cf = JsonCustomFloat(value)
	return nil
}

type JsonCustomInt int

func (ci *JsonCustomInt) UnmarshalJSON(b []byte) error {
	s := string(b)
	if s == "null" || s == `""` || s == "" {
		*ci = 0
		return nil
	}
	if s[0] == '"' && s[len(s)-1] == '"' {
		s = s[1 : len(s)-1]
	}
	value, err := strconv.Atoi(s)
	if err != nil {
		return err
	}
	*ci = JsonCustomInt(value)
	return nil
}
