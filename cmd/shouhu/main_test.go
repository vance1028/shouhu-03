package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"shouhu/internal/errs"
)

// output runs one command and hands back what it printed.
func output(t *testing.T, args ...string) string {
	t.Helper()
	var buf bytes.Buffer
	if err := run(args, &buf); err != nil {
		t.Fatalf("shouhu %s: %v", strings.Join(args, " "), err)
	}
	return buf.String()
}

func TestNoArgumentsPrintsTheUsage(t *testing.T) {
	got := output(t)
	if !strings.Contains(got, "shouhu - 自然保护区生态守护台账") {
		t.Errorf("the usage did not print: %s", got)
	}
	for _, command := range []string{"overview", "walk", "sweep", "ledger", "serve"} {
		if !strings.Contains(got, command) {
			t.Errorf("the usage does not mention %q", command)
		}
	}
}

func TestVersionAndHelp(t *testing.T) {
	if got := output(t, "version"); !strings.Contains(got, "shouhu 0.6.0") {
		t.Errorf("version printed %q", got)
	}
	for _, arg := range []string{"help", "-h", "--help"} {
		if got := output(t, arg); !strings.Contains(got, "usage: shouhu") {
			t.Errorf("%s printed %q", arg, got)
		}
	}
}

func TestUnknownCommand(t *testing.T) {
	var buf bytes.Buffer
	err := run([]string{"patrol"}, &buf)
	if err == nil {
		t.Fatal("an unknown command was accepted")
	}
	if !errors.Is(err, errs.BadRequest) {
		t.Errorf("an unknown command reported %v", err)
	}
	if got := exitCode(err); got != 2 {
		t.Errorf("an unknown command exits %d, want 2", got)
	}
	if !strings.Contains(buf.String(), "usage: shouhu") {
		t.Error("an unknown command did not print the usage")
	}
}

func TestExitCodes(t *testing.T) {
	cases := []struct {
		err  error
		want int
	}{
		{nil, 0},
		{errs.New(errs.CodeBadRequest, "nonsense"), 2},
		{errs.New(errs.CodeCancelled, "gave up"), 3},
		{errs.New(errs.CodeStationBusy, "full"), 4},
		{errs.New(errs.CodeCameraNotFound, "C-99"), 1},
		{errors.New("something else"), 1},
	}
	for _, tc := range cases {
		if got := exitCode(tc.err); got != tc.want {
			t.Errorf("exitCode(%v) = %d, want %d", tc.err, got, tc.want)
		}
	}
}

func TestOverviewCommand(t *testing.T) {
	got := output(t, "overview")
	for _, want := range []string{
		"第 30 天，7 个网格，1450 公顷，其中 1 格禁止放归",
		"相机 8 台，在拍 6 台，可用 4 台",
		"名录 7 种，已拍到 7 种，其中重点 4 种",
		"影像 17 张，已鉴定 12 张，已复核 6 张（35%），待办 11 张",
		"计数 40 只次，夜间 8 张",
		"救护 5 例，在治 1 例，已放归 2 例",
		"威胁 6 条，未处置 4 条，权重 18",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the overview does not carry %q:\n%s", want, got)
		}
	}
}

func TestCellsCommand(t *testing.T) {
	got := output(t, "cells")
	for _, want := range []string{
		"G-01", "核心林窗", "林地", "240公顷",
		"G-05", "西沟冷杉", "-600m",
		"G-06", "-900m",
		"G-07", "裸岩", "禁止",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the cells do not carry %q:\n%s", want, got)
		}
	}
	if strings.Count(got, "\n") != 8 {
		t.Errorf("%d line(s) of cells, want 8 (a header and seven cells)",
			strings.Count(got, "\n"))
	}
}

func TestPlacementsCommand(t *testing.T) {
	got := output(t, "placements")
	// The cells west of and south of the stake are the interesting ones: their
	// offsets are negative and still have to land on a band of the legend.
	for _, want := range []string{"边界带", "外围三带", "外围二带", "核心区", "缓冲一带"} {
		if !strings.Contains(got, want) {
			t.Errorf("the placements do not carry %q:\n%s", want, got)
		}
	}
}

func TestBandsCommand(t *testing.T) {
	got := output(t, "bands")
	for _, want := range []string{"核心区", "710公顷", "缓冲一带", "180公顷", "边界带", "210公顷"} {
		if !strings.Contains(got, want) {
			t.Errorf("the bands do not carry %q:\n%s", want, got)
		}
	}
}

func TestSpeciesAndGradesCommands(t *testing.T) {
	species := output(t, "species")
	for _, want := range []string{"SP-001", "雪豹", "国家一级", "SP-006", "岩羊", "一般"} {
		if !strings.Contains(species, want) {
			t.Errorf("the species do not carry %q:\n%s", want, species)
		}
	}

	grades := output(t, "grades")
	for _, want := range []string{"国家一级", "2 种", "国家二级", "省级", "一般"} {
		if !strings.Contains(grades, want) {
			t.Errorf("the grades do not carry %q:\n%s", want, grades)
		}
	}
}

func TestCamerasCommand(t *testing.T) {
	got := output(t, "cameras")
	for _, want := range []string{"C-01", "核心一号", "在拍", "C-06", "被盗", "C-08", "已撤收"} {
		if !strings.Contains(got, want) {
			t.Errorf("the cameras do not carry %q:\n%s", want, got)
		}
	}

	one := output(t, "cameras", "-cell", "G-01")
	if !strings.Contains(one, "C-01") || !strings.Contains(one, "C-02") {
		t.Errorf("the G-01 cameras are missing:\n%s", one)
	}
	if strings.Contains(one, "C-03") {
		t.Errorf("the G-01 cameras carry a post from another cell:\n%s", one)
	}

	var buf bytes.Buffer
	if err := run([]string{"cameras", "-cell", "G-99"}, &buf); err == nil {
		t.Error("a cell that does not exist was accepted")
	}
}

func TestSightingsCommand(t *testing.T) {
	got := output(t, "sightings")
	for _, want := range []string{"S-0001", "S-0017", "待鉴定", "雪豹"} {
		if !strings.Contains(got, want) {
			t.Errorf("the sightings do not carry %q:\n%s", want, got)
		}
	}

	one := output(t, "sightings", "-species", "SP-001")
	if strings.Count(one, "\n") != 3 {
		t.Errorf("%d line(s) for SP-001, want 3 (a header and two frames):\n%s",
			strings.Count(one, "\n"), one)
	}

	inCell := output(t, "sightings", "-cell", "G-03")
	if !strings.Contains(inCell, "S-0015") {
		t.Errorf("the G-03 sightings are missing S-0015:\n%s", inCell)
	}

	var buf bytes.Buffer
	if err := run([]string{"sightings", "-species", "SP-999"}, &buf); err == nil {
		t.Error("a species that is not on the list was accepted")
	}
	if err := run([]string{"sightings", "-cell", "G-99"}, &buf); err == nil {
		t.Error("a cell that does not exist was accepted")
	}
}

func TestHoursCommand(t *testing.T) {
	got := output(t, "hours")
	for _, want := range []string{"23", "03", "16"} {
		if !strings.Contains(got, want) {
			t.Errorf("the hours do not carry %q:\n%s", want, got)
		}
	}
	// Only the hours that have frames are printed: twelve of them plus a header.
	if strings.Count(got, "\n") != 13 {
		t.Errorf("%d line(s) of hours, want 13:\n%s", strings.Count(got, "\n"), got)
	}
}

func TestWorklistCommand(t *testing.T) {
	got := output(t, "worklist")
	for _, want := range []string{"S-0007", "S-0017", "待复核", "待鉴定", "共 11 张，涉及 5 个网格"} {
		if !strings.Contains(got, want) {
			t.Errorf("the worklist does not carry %q:\n%s", want, got)
		}
	}
}

func TestWalkCommand(t *testing.T) {
	got := output(t, "walk")
	if !strings.Contains(got, "复核 10 张，起始 6 张，追加交叉核对 4 张，剩余 1 张") {
		t.Errorf("the walk did not report what it did:\n%s", got)
	}
	for _, want := range []string{"S-0007", "S-0013", "S-0016", "邻格交叉核对"} {
		if !strings.Contains(got, want) {
			t.Errorf("the walk does not carry %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "S-0017") {
		t.Errorf("the walk went through a frame nothing called for:\n%s", got)
	}

	signed := output(t, "walk", "-warden", "护林员乙")
	if !strings.Contains(signed, "护林员乙 复核") {
		t.Errorf("the walk was not signed to the warden given:\n%s", signed)
	}
}

func TestSweepCommand(t *testing.T) {
	got := output(t, "sweep")
	if !strings.Contains(got, "巡检 7 台，正常 4 台，异常 3 台，需上山 3 台，待取影像 17 张") {
		t.Errorf("the sweep did not report what it found:\n%s", got)
	}
	for _, want := range []string{"CAMERA_FLAT", "CAMERA_STOLEN", "CARD_FULL", "派人巡查",
		"最重处置：派人巡查"} {
		if !strings.Contains(got, want) {
			t.Errorf("the sweep does not carry %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "C-08") {
		t.Errorf("the sweep went out to a post that was taken in:\n%s", got)
	}
}

func TestLedgerCommand(t *testing.T) {
	got := output(t, "ledger")
	for _, want := range []string{
		"R-001", "马麝", "在治", "左前肢骨折",
		"R-002", "第19天放归G-06",
		"R-003", "第17天失血",
		"R-005", "已转运",
		"共 5 例：在治 1，放归 2，死亡 1，转运 1，戴环 1，护理 23 天，放归率 50%",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the ledger does not carry %q:\n%s", want, got)
		}
	}
}

func TestRingsCommand(t *testing.T) {
	got := output(t, "rings")
	for _, want := range []string{"B-0142", "R-002", "岩羊", "G-06", "第19天"} {
		if !strings.Contains(got, want) {
			t.Errorf("the rings do not carry %q:\n%s", want, got)
		}
	}
}

func TestThreatsCommand(t *testing.T) {
	got := output(t, "threats")
	for _, want := range []string{"G-05", "猎套", "G-02", "盗伐", "违规放牧", "外来入侵", "遗留垃圾"} {
		if !strings.Contains(got, want) {
			t.Errorf("the threats do not carry %q:\n%s", want, got)
		}
	}
}

func TestWatchlistCommand(t *testing.T) {
	got := output(t, "watchlist")
	for _, want := range []string{"SP-001", "雪豹", "SP-002", "黑颈鹤", "SP-003", "马麝", "SP-004", "藏雪鸡"} {
		if !strings.Contains(got, want) {
			t.Errorf("the watchlist does not carry %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "岩羊") {
		t.Errorf("the watchlist carries a species nobody reports on:\n%s", got)
	}
	// A header and the four species the station reports on.
	if strings.Count(got, "\n") != 5 {
		t.Errorf("%d line(s) of watchlist, want 5:\n%s", strings.Count(got, "\n"), got)
	}
}

func TestBadFlag(t *testing.T) {
	var buf bytes.Buffer
	if err := run([]string{"overview", "-nonsense"}, &buf); err == nil {
		t.Error("a flag nobody knows was accepted")
	}
}

func TestNewAppLoadsTheDemoDataSet(t *testing.T) {
	var buf bytes.Buffer
	application, err := newApp(&buf)
	if err != nil {
		t.Fatalf("build the app: %v", err)
	}
	if got := application.store.Today(); got != 30 {
		t.Errorf("the app stands on day %d, want 30", got)
	}
	if application.grid == nil || application.census == nil || application.rescue == nil ||
		application.worklist == nil || application.sweep == nil || application.report == nil {
		t.Error("the app was built with a service missing")
	}
	if got := application.report.Overview().Cells; got != 7 {
		t.Errorf("the app sees %d cell(s), want 7", got)
	}
	if application.handler(nil) == nil {
		t.Error("the app built no HTTP handler")
	}
}
