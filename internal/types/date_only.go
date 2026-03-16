package types

import (
	"encoding/json"
	"time"
)

type DateOnly struct {
	Time  time.Time
	Valid bool
}

func (u DateOnly) IsValid() bool {
	return u.Valid
}

func (u *DateOnly) UnmarshalJSON(data []byte) error {
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}
	if str == "" {
		u.Time = time.Time{}
		u.Valid = false
		return nil
	}
	t, err := time.Parse(time.DateOnly, str)
	if err != nil {
		return err
	}
	u.Time = t
	u.Valid = true
	return nil
}

func (u DateOnly) MarshalJSON() ([]byte, error) {
	if !u.Valid {
		return []byte(`null`), nil
	}
	return json.Marshal(u.Time.Format(time.DateOnly))
}
