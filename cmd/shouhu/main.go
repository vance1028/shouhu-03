// Command shouhu runs the guard station of a nature reserve.
//
// The reserve is laid out as a grid of cells around a centre stake. Camera posts
// hang on trees inside those cells and file frames of whatever walked past; the
// station names what is on them, counts the species up, keeps the rescue room's
// files, and logs the threats the wardens find.
//
// The command line prints the same books the HTTP API serves.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sort"
	"syscall"
	"text/tabwriter"
	"time"

	"shouhu/internal/api"
	"shouhu/internal/census"
	"shouhu/internal/errs"
	"shouhu/internal/grid"
	"shouhu/internal/model"
	"shouhu/internal/report"
	"shouhu/internal/rescue"
	"shouhu/internal/seed"
	"shouhu/internal/store"
	"shouhu/internal/sweep"
	"shouhu/internal/triage"
	"shouhu/internal/worklist"
)

// version is the build identity reported by the version subcommand.
const version = "shouhu 0.6.0"

const usage = `shouhu - 自然保护区生态守护台账

usage: shouhu <command> [flags]

commands:
  overview     print the season in one screen
  cells        print the reserve's grid
  placements   print where every cell sits on the map legend
  bands        print the reserve per band of the legend
  species      print the census per species
  grades       print the census per protection grade
  cameras      print the camera posts
  sightings    print the frames on the books
  hours        print the census per hour of the day
  worklist     print the frames a warden still has to go through
  walk         walk the worklist and print what the walk did
  sweep        check every camera post at once and print what was found
  ledger       print the rescue room's ledger
  rings        print the rings the station has put out
  threats      print the pressure on every cell
  watchlist    print what the station has to report on
  serve        run the HTTP API
  version      print the build identity
  help         print this text

flags:
  -cell <id>      narrow a listing to one grid cell
  -species <code> narrow a listing to one species
  -warden <name>  who the work is signed to
  -addr <host:port> what serve listens on
`

// app bundles the service graph.
type app struct {
	store    *store.Store
	grid     *grid.Service
	census   *census.Service
	rescue   *rescue.Service
	worklist *worklist.Service
	sweep    *sweep.Service
	report   *report.Service
	out      io.Writer
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "shouhu:", err)
		os.Exit(exitCode(err))
	}
}

// exitCode maps a failure onto a process exit code.
func exitCode(err error) int {
	switch {
	case err == nil:
		return 0
	case errors.Is(err, errs.StationBusy):
		return 4
	case errors.Is(err, errs.Cancelled),
		errors.Is(err, context.Canceled),
		errors.Is(err, context.DeadlineExceeded):
		return 3
	case errors.Is(err, errs.BadRequest):
		return 2
	default:
		return 1
	}
}

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		fmt.Fprint(out, usage)
		return nil
	}

	command, rest := args[0], args[1:]
	switch command {
	case "version":
		fmt.Fprintln(out, version)
		return nil
	case "help", "-h", "--help":
		fmt.Fprint(out, usage)
		return nil
	}

	fs := flag.NewFlagSet(command, flag.ContinueOnError)
	fs.SetOutput(out)
	cell := fs.String("cell", "", "narrow a listing to one grid cell")
	species := fs.String("species", "", "narrow a listing to one species")
	warden := fs.String("warden", seed.Warden, "who the work is signed to")
	addr := fs.String("addr", "127.0.0.1:8800", "listen address")
	if err := fs.Parse(rest); err != nil {
		return errs.New(errs.CodeBadRequest, "%s: %v", command, err)
	}

	application, err := newApp(out)
	if err != nil {
		return err
	}

	switch command {
	case "overview":
		return application.overview()
	case "cells":
		return application.cells()
	case "placements":
		return application.placements()
	case "bands":
		return application.bands()
	case "species":
		return application.species()
	case "grades":
		return application.grades()
	case "cameras":
		return application.cameras(*cell)
	case "sightings":
		return application.sightings(*cell, *species)
	case "hours":
		return application.hours()
	case "worklist":
		return application.worklistCmd()
	case "walk":
		return application.walk(*warden)
	case "sweep":
		return application.sweepCmd(*warden)
	case "ledger":
		return application.ledger()
	case "rings":
		return application.rings()
	case "threats":
		return application.threats()
	case "watchlist":
		return application.watchlist()
	case "serve":
		return application.serve(*addr)
	default:
		fmt.Fprint(out, usage)
		return errs.New(errs.CodeBadRequest, "unknown command %q", command)
	}
}

// newApp builds the service graph and loads the demo data set.
func newApp(out io.Writer) (*app, error) {
	st := store.New()
	if err := seed.Load(st); err != nil {
		return nil, err
	}
	grids := grid.New(st)
	censuses := census.New(st)
	rescues := rescue.New(st)
	worklists := worklist.New(st, grids)
	return &app{
		store:    st,
		grid:     grids,
		census:   censuses,
		rescue:   rescues,
		worklist: worklists,
		sweep:    sweep.New(st),
		report:   report.New(st, grids, censuses, rescues, worklists),
		out:      out,
	}, nil
}

// table opens a padded table on the command's output.
func (a *app) table() *tabwriter.Writer {
	return tabwriter.NewWriter(a.out, 0, 0, 2, ' ', 0)
}

func (a *app) overview() error {
	o := a.report.Overview()
	fmt.Fprintf(a.out, "第 %d 天，%d 个网格，%d 公顷，其中 %d 格禁止放归\n",
		o.Day, o.Cells, o.AreaHa, o.ClosedCells)
	fmt.Fprintf(a.out, "相机 %d 台，在拍 %d 台，可用 %d 台\n",
		o.Cameras, o.LiveCameras, o.UsableCameras)
	fmt.Fprintf(a.out, "名录 %d 种，已拍到 %d 种，其中重点 %d 种\n",
		o.Species, o.SeenSpecies, o.WatchedSeen)
	fmt.Fprintf(a.out, "影像 %d 张，已鉴定 %d 张，已复核 %d 张（%d%%），待办 %d 张\n",
		o.Frames, o.NamedFrames, o.ReviewedFrames, o.ReviewedPercent(), o.PendingFrames)
	fmt.Fprintf(a.out, "计数 %d 只次，夜间 %d 张\n", o.Head, o.NightFrames)
	fmt.Fprintf(a.out, "救护 %d 例，在治 %d 例，已放归 %d 例\n",
		o.Patients, o.InCare, o.Released)
	fmt.Fprintf(a.out, "威胁 %d 条，未处置 %d 条，权重 %d\n",
		o.Threats, o.StandingThreats, o.ThreatWeight)
	return nil
}

func (a *app) cells() error {
	w := a.table()
	fmt.Fprintln(w, "网格\t名称\t生境\t东偏\t北偏\t面积\t放归")
	for _, cell := range a.store.ListCells() {
		gate := "允许"
		if cell.Closed {
			gate = "禁止"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%dm\t%dm\t%d公顷\t%s\n",
			cell.ID, cell.Name, model.HabitatLabel(cell.Habitat),
			cell.EastingM, cell.NorthingM, cell.AreaHa, gate)
	}
	return w.Flush()
}

func (a *app) placements() error {
	w := a.table()
	fmt.Fprintln(w, "网格\t名称\t东偏\t东带\t北偏\t北带\t环")
	for _, placement := range a.report.Placements() {
		fmt.Fprintf(w, "%s\t%s\t%dm\t%s\t%dm\t%s\t%d\n",
			placement.CellID, placement.Name,
			placement.EastingM, placement.EastBandName,
			placement.NorthingM, placement.NorthBandName, placement.Ring)
	}
	return w.Flush()
}

func (a *app) bands() error {
	w := a.table()
	fmt.Fprintln(w, "带\t名称\t网格\t面积\t相机")
	for _, band := range a.report.Bands() {
		fmt.Fprintf(w, "%d\t%s\t%d\t%d公顷\t%d\n",
			band.Band, band.Name, band.Cells, band.AreaHa, band.Cameras)
	}
	return w.Flush()
}

func (a *app) species() error {
	w := a.table()
	fmt.Fprintln(w, "编码\t名称\t等级\t影像\t只次\t相机\t网格\t首见\t夜间")
	for _, row := range a.report.Species() {
		fmt.Fprintf(w, "%s\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\n",
			row.SpeciesCode, row.Name, row.GradeLabel,
			row.Frames, row.Head, row.Cameras, row.Cells, row.FirstDay, row.NightFrames)
	}
	return w.Flush()
}

func (a *app) grades() error {
	w := a.table()
	fmt.Fprintln(w, "等级\t已拍到\t影像\t只次")
	for _, row := range a.report.Grades() {
		fmt.Fprintf(w, "%s\t%d 种\t%d\t%d\n", row.Label, row.Species, row.Frames, row.Head)
	}
	return w.Flush()
}

func (a *app) cameras(cellID string) error {
	if cellID != "" {
		if _, err := a.store.Cell(cellID); err != nil {
			return err
		}
	}
	w := a.table()
	fmt.Fprintln(w, "编号\t名称\t网格\t状态\t电量\t存储\t上次巡查\t可用")
	for _, camera := range a.store.ListCameras(store.CameraFilter{CellID: cellID}) {
		usable := "否"
		if camera.Usable() {
			usable = "是"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%d%%\t%d%%\t第%d天\t%s\n",
			camera.ID, camera.Name, camera.CellID,
			model.CameraStateLabel(camera.State),
			camera.BatteryPercent, camera.CardPercent, camera.LastCheckDay, usable)
	}
	return w.Flush()
}

func (a *app) sightings(cellID, speciesCode string) error {
	if speciesCode != "" {
		if _, err := a.store.Species(speciesCode); err != nil {
			return err
		}
	}
	cameras := map[string]bool{}
	if cellID != "" {
		if _, err := a.store.Cell(cellID); err != nil {
			return err
		}
		for _, camera := range a.store.ListCameras(store.CameraFilter{CellID: cellID}) {
			cameras[camera.ID] = true
		}
	}

	w := a.table()
	fmt.Fprintln(w, "编号\t相机\t天\t时\t物种\t只数\t夜间\t复核")
	for _, sighting := range a.store.ListSightings(store.SightingFilter{SpeciesCode: speciesCode}) {
		if cellID != "" && !cameras[sighting.CameraID] {
			continue
		}
		name := "待鉴定"
		if sighting.Named() {
			if one, err := a.store.Species(sighting.SpeciesCode); err == nil {
				name = one.Name
			}
		}
		night, done := "否", "否"
		if sighting.AtNight() {
			night = "是"
		}
		if sighting.Reviewed {
			done = "是"
		}
		fmt.Fprintf(w, "%s\t%s\t%d\t%02d\t%s\t%d\t%s\t%s\n",
			sighting.ID, sighting.CameraID, sighting.Day, sighting.Hour,
			name, sighting.Head, night, done)
	}
	return w.Flush()
}

func (a *app) hours() error {
	w := a.table()
	fmt.Fprintln(w, "时\t影像\t只次\t夜间")
	for _, row := range a.report.Hours() {
		if row.Frames == 0 {
			continue
		}
		night := "否"
		if row.Night {
			night = "是"
		}
		fmt.Fprintf(w, "%02d\t%d\t%d\t%s\n", row.Hour, row.Frames, row.Head, night)
	}
	return w.Flush()
}

func (a *app) worklistCmd() error {
	w := a.table()
	fmt.Fprintln(w, "影像\t相机\t网格\t天\t时\t物种\t事由")
	for _, item := range a.worklist.Pending() {
		code := item.SpeciesCode
		if code == "" {
			code = "-"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%d\t%02d\t%s\t%s\n",
			item.SightingID, item.CameraID, item.CellID,
			item.Day, item.Hour, code, item.Reason)
	}
	if err := w.Flush(); err != nil {
		return err
	}
	rows := a.report.PendingByCell()
	fmt.Fprintf(a.out, "共 %d 张，涉及 %d 个网格\n", len(a.worklist.Pending()), len(rows))
	return nil
}

func (a *app) walk(warden string) error {
	round, err := a.worklist.Walk(warden)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "%s 复核 %d 张，起始 %d 张，追加交叉核对 %d 张，剩余 %d 张\n",
		round.Warden, round.Reviewed, round.Started, round.FollowUps, round.Left)
	w := a.table()
	fmt.Fprintln(w, "影像\t事由\t物种\t追加")
	for _, walked := range round.Walked {
		code := walked.SpeciesCode
		if code == "" {
			code = "-"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%d\n",
			walked.SightingID, walked.Reason, code, walked.AddedFollowUps)
	}
	return w.Flush()
}

func (a *app) sweepCmd(warden string) error {
	round, err := a.sweep.Run(warden)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "%s 巡检 %d 台，正常 %d 台，异常 %d 台，需上山 %d 台，待取影像 %d 张\n",
		round.Warden, round.Posts, round.Ok, round.Faulty, round.NeedAVisit, round.Frames)
	w := a.table()
	fmt.Fprintln(w, "相机\t网格\t电量\t存储\t影像\t结论\t处置")
	for _, check := range round.Checks {
		verdict := "正常"
		if !check.Ok {
			verdict = string(check.Code)
		}
		fmt.Fprintf(w, "%s\t%s\t%d%%\t%d%%\t%d\t%s\t%s\n",
			check.CameraID, check.CellID, check.BatteryPercent, check.CardPercent,
			check.Frames, verdict, triage.ReactionLabel(check.Reaction))
	}
	if err := w.Flush(); err != nil {
		return err
	}
	faults := sweep.Faults(round)
	fmt.Fprintf(a.out, "最重处置：%s\n", triage.ReactionLabel(triage.Worst(faults)))
	for _, tally := range triage.Tallies(faults) {
		if tally.Failures == 0 {
			continue
		}
		fmt.Fprintf(a.out, "  %s %d 台\n", tally.Label, tally.Failures)
	}
	return nil
}

func (a *app) ledger() error {
	w := a.table()
	fmt.Fprintln(w, "编号\t物种\t等级\t收容\t状态\t病情\t结局\t天数")
	for _, line := range a.report.Ledger() {
		outcome := "-"
		switch {
		case line.OutcomeCellID != "":
			outcome = fmt.Sprintf("第%d天放归%s", line.OutcomeDay, line.OutcomeCellID)
		case line.Cause != "":
			outcome = fmt.Sprintf("第%d天%s", line.OutcomeDay, line.Cause)
		case line.State == model.PatientMoved:
			outcome = "已转运"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t第%d天\t%s\t%s\t%s\t%d\n",
			line.PatientID, line.SpeciesName, line.GradeLabel, line.IntakeDay,
			line.StateLabel, line.Condition, outcome, line.DaysInCare)
	}
	if err := w.Flush(); err != nil {
		return err
	}
	room := a.report.Room()
	fmt.Fprintf(a.out, "共 %d 例：在治 %d，放归 %d，死亡 %d，转运 %d，戴环 %d，护理 %d 天，放归率 %d%%\n",
		room.Patients, room.InCare, room.Released, room.Died, room.Moved,
		room.Ringed, room.CareDays, room.ReleasePercent())
	return nil
}

func (a *app) rings() error {
	w := a.table()
	fmt.Fprintln(w, "环号\t档案\t物种\t放归网格\t天")
	for _, row := range a.report.Rings() {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t第%d天\n",
			row.RingNo, row.PatientID, row.SpeciesName, row.CellID, row.Day)
	}
	return w.Flush()
}

func (a *app) threats() error {
	w := a.table()
	fmt.Fprintln(w, "网格\t名称\t生境\t条数\t未处置\t权重\t最重")
	for _, row := range a.report.Threats() {
		worst := row.WorstLabel
		if worst == "" {
			worst = "-"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%d\t%d\t%d\t%s\n",
			row.CellID, row.Name, row.HabitatLabel,
			row.Threats, row.Standing, row.Weight, worst)
	}
	if err := w.Flush(); err != nil {
		return err
	}
	second := a.table()
	fmt.Fprintln(second, "类型\t条数\t未处置\t权重")
	for _, row := range a.report.ThreatKinds() {
		fmt.Fprintf(second, "%s\t%d\t%d\t%d\n", row.Label, row.Logged, row.Standing, row.Weight)
	}
	return second.Flush()
}

func (a *app) watchlist() error {
	w := a.table()
	fmt.Fprintln(w, "编码\t名称\t等级\t影像\t网格\t首见\t救护\t放归")
	rows := a.report.Watchlist()
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].SpeciesCode < rows[j].SpeciesCode })
	for _, row := range rows {
		fmt.Fprintf(w, "%s\t%s\t%s\t%d\t%d\t第%d天\t%d\t%d\n",
			row.SpeciesCode, row.Name, row.GradeLabel,
			row.Frames, row.Cells, row.FirstDay, row.Patients, row.Released)
	}
	return w.Flush()
}

// handler builds the HTTP handler of the service.
func (a *app) handler(logger *log.Logger) http.Handler {
	return api.NewServer(api.Deps{
		Store:    a.store,
		Grid:     a.grid,
		Census:   a.census,
		Rescue:   a.rescue,
		Worklist: a.worklist,
		Sweep:    a.sweep,
		Report:   a.report,
		Logger:   logger,
	})
}

func (a *app) serve(addr string) error {
	logger := log.New(os.Stderr, "shouhu ", log.LstdFlags)
	server := &http.Server{
		Addr:              addr,
		Handler:           a.handler(logger),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		logger.Printf("listening on %s", addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
			return
		}
		errCh <- nil
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	}
}
