package services

import (
	"testing"

	"NetworkAuth/models"
)

// ============================================================================
// CardDurationToMinutes 测试
//
// 函数签名：func CardDurationToMinutes(value int, unit string) (int, error)
// 逻辑：
//   - unit == "permanent" → 返回 models.CardDurationPermanent (-1)
//   - unit 必须是 durationUnitMinutes 表中的合法单位 (minute/hour/day/week/month/year)
//   - value <= 0 → 返回错误 "时长必须大于0"
//   - 返回值 = value * durationUnitMinutes[unit]
// ============================================================================

func TestCardDurationToMinutes_Permanent(t *testing.T) {
	// permanent 单位应返回永久标记 -1，且不受 value 影响
	cases := []int{0, 1, 100, -999}
	for _, v := range cases {
		minutes, err := CardDurationToMinutes(v, "permanent")
		if err != nil {
			t.Fatalf("permanent 单位不应返回错误 (value=%d)，got err: %v", v, err)
		}
		if minutes != models.CardDurationPermanent {
			t.Fatalf("permanent 应返回 %d，got %d (value=%d)", models.CardDurationPermanent, minutes, v)
		}
	}
}

func TestCardDurationToMinutes_Minute(t *testing.T) {
	// 1 minute = 1 分钟
	minutes, err := CardDurationToMinutes(1, "minute")
	if err != nil {
		t.Fatalf("minute 转换不应返回错误：%v", err)
	}
	if minutes != 1 {
		t.Fatalf("1 minute 应为 1 分钟，got %d", minutes)
	}
	// 23 minutes = 60 分钟
	minutes, err = CardDurationToMinutes(60, "minute")
	if err != nil {
		t.Fatalf("minute 转换不应返回错误：%v", err)
	}
	if minutes != 60 {
		t.Fatalf("60 minute 应为 60 分钟，got %d", minutes)
	}
}

func TestCardDurationToMinutes_Hour(t *testing.T) {
	// 1 hour = 60 分钟
	minutes, err := CardDurationToMinutes(1, "hour")
	if err != nil {
		t.Fatalf("hour 转换不应返回错误：%v", err)
	}
	if minutes != 60 {
		t.Fatalf("1 hour 应为 60 分钟，got %d", minutes)
	}
	// 10 hours = 1440 分钟
	minutes, err = CardDurationToMinutes(24, "hour")
	if err != nil {
		t.Fatalf("hour 转换不应返回错误：%v", err)
	}
	if minutes != 24*60 {
		t.Fatalf("24 hour 应为 %d 分钟，got %d", 24*60, minutes)
	}
}

func TestCardDurationToMinutes_Day(t *testing.T) {
	// 1 day = 1440 分钟
	minutes, err := CardDurationToMinutes(1, "day")
	if err != nil {
		t.Fatalf("day 转换不应返回错误：%v", err)
	}
	if minutes != 24*60 {
		t.Fatalf("1 day 应为 %d 分钟，got %d", 24*60, minutes)
	}
	// 13 days = 43200 分钟
	minutes, err = CardDurationToMinutes(30, "day")
	if err != nil {
		t.Fatalf("day 转换不应返回错误：%v", err)
	}
	if minutes != 30*24*60 {
		t.Fatalf("30 day 应为 %d 分钟，got %d", 30*24*60, minutes)
	}
}

func TestCardDurationToMinutes_Week(t *testing.T) {
	// 1 week = 7*24*60 = 10080 分钟
	minutes, err := CardDurationToMinutes(1, "week")
	if err != nil {
		t.Fatalf("week 转换不应返回错误：%v", err)
	}
	want := 7 * 24 * 60
	if minutes != want {
		t.Fatalf("1 week 应为 %d 分钟，got %d", want, minutes)
	}
	// 4 weeks = 40320 分钟
	minutes, err = CardDurationToMinutes(4, "week")
	if err != nil {
		t.Fatalf("week 转换不应返回错误：%v", err)
	}
	want = 4 * 7 * 24 * 60
	if minutes != want {
		t.Fatalf("4 week 应为 %d 分钟，got %d", want, minutes)
	}
}

func TestCardDurationToMinutes_Month(t *testing.T) {
	// 1 month = 30*24*60 = 43200 分钟
	minutes, err := CardDurationToMinutes(1, "month")
	if err != nil {
		t.Fatalf("month 转换不应返回错误：%v", err)
	}
	want := 30 * 24 * 60
	if minutes != want {
		t.Fatalf("1 month 应为 %d 分钟，got %d", want, minutes)
	}
	// 12 months = 525600 分钟
	minutes, err = CardDurationToMinutes(12, "month")
	if err != nil {
		t.Fatalf("month 转换不应返回错误：%v", err)
	}
	want = 12 * 30 * 24 * 60
	if minutes != want {
		t.Fatalf("12 month 应为 %d 分钟，got %d", want, minutes)
	}
}

func TestCardDurationToMinutes_Year(t *testing.T) {
	// 1 year = 365*24*60 = 525600 分钟
	minutes, err := CardDurationToMinutes(1, "year")
	if err != nil {
		t.Fatalf("year 转换不应返回错误：%v", err)
	}
	want := 365 * 24 * 60
	if minutes != want {
		t.Fatalf("1 year 应为 %d 分钟，got %d", want, minutes)
	}
	// 2 years = 1051200 分钟
	minutes, err = CardDurationToMinutes(2, "year")
	if err != nil {
		t.Fatalf("year 转换不应返回错误：%v", err)
	}
	want = 2 * 365 * 24 * 60
	if minutes != want {
		t.Fatalf("2 year 应为 %d 分钟，got %d", want, minutes)
	}
}

func TestCardDurationToMinutes_AllUnits(t *testing.T) {
	// 表驱动：验证所有合法单位的换算因子
	cases := []struct {
		value int
		unit  string
		want  int
	}{
		{1, "minute", 1},
		{5, "minute", 5},
		{1, "hour", 60},
		{2, "hour", 120},
		{1, "day", 24 * 60},
		{7, "day", 7 * 24 * 60},
		{1, "week", 7 * 24 * 60},
		{2, "week", 2 * 7 * 24 * 60},
		{1, "month", 30 * 24 * 60},
		{6, "month", 6 * 30 * 24 * 60},
		{1, "year", 365 * 24 * 60},
		{3, "year", 3 * 365 * 24 * 60},
	}
	for _, c := range cases {
		t.Run(c.unit, func(t *testing.T) {
			got, err := CardDurationToMinutes(c.value, c.unit)
			if err != nil {
				t.Fatalf("CardDurationToMinutes(%d, %q) 返回错误：%v", c.value, c.unit, err)
			}
			if got != c.want {
				t.Fatalf("CardDurationToMinutes(%d, %q) = %d，want %d", c.value, c.unit, got, c.want)
			}
		})
	}
}

// ============================================================================
// 边界值与错误路径测试
// ============================================================================

func TestCardDurationToMinutes_ZeroValue(t *testing.T) {
	// value=0 对非 permanent 单位应返回错误
	units := []string{"minute", "hour", "day", "week", "month", "year"}
	for _, unit := range units {
		_, err := CardDurationToMinutes(0, unit)
		if err == nil {
			t.Fatalf("value=0 对单位 %q 应返回错误", unit)
		}
	}
}

func TestCardDurationToMinutes_NegativeValue(t *testing.T) {
	// 负数值应返回错误
	units := []string{"minute", "hour", "day", "week", "month", "year"}
	for _, unit := range units {
		_, err := CardDurationToMinutes(-1, unit)
		if err == nil {
			t.Fatalf("value=-1 对单位 %q 应返回错误", unit)
		}
		_, err = CardDurationToMinutes(-100, unit)
		if err == nil {
			t.Fatalf("value=-100 对单位 %q 应返回错误", unit)
		}
	}
}

func TestCardDurationToMinutes_UnknownUnit(t *testing.T) {
	// 不支持的单位应返回错误
	unknownUnits := []string{"decade", "century", "", "MINUTE", "Hour", "seconds"}
	for _, unit := range unknownUnits {
		_, err := CardDurationToMinutes(1, unit)
		if err == nil {
			t.Fatalf("不支持的单位 %q 应返回错误", unit)
		}
	}
}

func TestCardDurationToMinutes_PermanentIgnoresValueCheck(t *testing.T) {
	// permanent 单位优先于 value 校验：即使 value=0 或负数也返回 -1
	cases := []int{0, -1, -100}
	for _, v := range cases {
		minutes, err := CardDurationToMinutes(v, "permanent")
		if err != nil {
			t.Fatalf("permanent 单位不应因 value=%d 返回错误：%v", v, err)
		}
		if minutes != models.CardDurationPermanent {
			t.Fatalf("permanent (value=%d) 应返回 %d，got %d", v, models.CardDurationPermanent, minutes)
		}
	}
}
