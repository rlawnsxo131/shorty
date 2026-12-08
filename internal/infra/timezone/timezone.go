package timezone

import (
	"time"
	_ "time/tzdata" // 내장 시간대 데이터베이스를 바이너리에 포함
)

// @TODO yaml 에서 설정하도록
func SetDefault(tz string) error {
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return err
	}
	time.Local = loc
	return nil
}
