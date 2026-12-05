package codegen

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/Toolifya/bracket/internal/console"
	"github.com/Toolifya/bracket/internal/di"
	"github.com/Toolifya/bracket/internal/event"
	"github.com/Toolifya/bracket/internal/form"
	"github.com/Toolifya/bracket/internal/load"
	"github.com/Toolifya/bracket/internal/migrate"
	"github.com/Toolifya/bracket/internal/model"
	"github.com/Toolifya/bracket/internal/policy"
	"github.com/Toolifya/bracket/internal/scheduler"
	"github.com/Toolifya/bracket/internal/validate"
	"github.com/Toolifya/bracket/internal/views"
)

// Result describes a generation run. Each Changed flag refers to one output
// file; the count fields describe the generated content.
type Result struct {
	Path    string
	Routes  int
	Changed bool

	URLsPath    string
	URLs        int
	URLsChanged bool

	ContainerPath    string
	Components       int
	Config           bool
	ContainerChanged bool

	ValidationPath    string
	Validated         int
	ValidationChanged bool

	BindingsPath    string
	Bindings        int
	BindingsChanged bool

	MigrationsPath    string
	Migrations        int
	MigrationsChanged bool

	CommandsPath    string
	Commands        int
	CommandsChanged bool

	SchedulesPath    string
	Schedules        int
	SchedulesChanged bool

	PoliciesPath    string
	Policies        int
	PoliciesChanged bool

	ViewsPath    string
	Views        int
	ViewsChanged bool

	EventsPath    string
	Events        int
	EventsChanged bool

	ModelsPath    string
	Models        int
	ModelsChanged bool
}

// Stale reports whether any generated file is out of date.
func (r Result) Stale() bool {
	return len(r.StaleFiles()) > 0
}

// StaleFiles returns the generated files that are out of date.
func (r Result) StaleFiles() []string {
	files := make([]string, 0, 12)
	if r.Changed {
		files = append(files, r.Path)
	}
	if r.URLsChanged {
		files = append(files, r.URLsPath)
	}
	if r.ContainerChanged {
		files = append(files, r.ContainerPath)
	}
	if r.ValidationChanged {
		files = append(files, r.ValidationPath)
	}
	if r.BindingsChanged {
		files = append(files, r.BindingsPath)
	}
	if r.MigrationsChanged {
		files = append(files, r.MigrationsPath)
	}
	if r.CommandsChanged {
		files = append(files, r.CommandsPath)
	}
	if r.SchedulesChanged {
		files = append(files, r.SchedulesPath)
	}
	if r.PoliciesChanged {
		files = append(files, r.PoliciesPath)
	}
	if r.ViewsChanged {
		files = append(files, r.ViewsPath)
	}
	if r.EventsChanged {
		files = append(files, r.EventsPath)
	}
	if r.ModelsChanged {
		files = append(files, r.ModelsPath)
	}
	return files
}

// Generate writes the generated files and reports which ones changed.
func Generate(dir string) (Result, error) {
	return run(dir, true)
}

// Check reports whether the generated files are stale without writing them.
func Check(dir string) (Result, error) {
	return run(dir, false)
}

func run(dir string, write bool) (Result, error) {
	pkg, err := Scan(dir)
	if err != nil {
		return Result{}, err
	}
	urlsContent, err := RenderURLs(pkg)
	if err != nil {
		return Result{}, err
	}

	containerModel, err := di.Scan(pkg.loaded)
	if err != nil {
		return Result{}, err
	}
	routesContent, err := RenderWith(pkg, containerModel)
	if err != nil {
		return Result{}, err
	}
	containerContent, err := di.Render(containerModel)
	if err != nil {
		return Result{}, err
	}

	validationModel, err := validate.Scan(pkg.loaded)
	if err != nil {
		return Result{}, err
	}
	validationContent, err := validate.Render(validationModel)
	if err != nil {
		return Result{}, err
	}

	bindingModel, err := form.Scan(pkg.loaded)
	if err != nil {
		return Result{}, err
	}
	bindingContent, err := form.Render(bindingModel)
	if err != nil {
		return Result{}, err
	}

	migrationModel, err := migrate.Scan(pkg.loaded)
	if err != nil {
		return Result{}, err
	}
	migrationContent, err := migrate.Render(migrationModel)
	if err != nil {
		return Result{}, err
	}

	commandModel, err := console.Scan(pkg.loaded)
	if err != nil {
		return Result{}, err
	}
	commandContent, err := console.RenderWith(commandModel, containerModel)
	if err != nil {
		return Result{}, err
	}

	scheduleModel, err := scheduler.Scan(pkg.loaded)
	if err != nil {
		return Result{}, err
	}
	scheduleContent, err := scheduler.RenderWith(scheduleModel, containerModel)
	if err != nil {
		return Result{}, err
	}

	policyModel, err := policy.Scan(pkg.loaded)
	if err != nil {
		return Result{}, err
	}
	policyContent, err := policy.RenderWith(policyModel, containerModel)
	if err != nil {
		return Result{}, err
	}

	viewModel, err := views.Scan(pkg.loaded)
	if err != nil {
		return Result{}, err
	}
	viewContent, err := views.Render(viewModel)
	if err != nil {
		return Result{}, err
	}

	eventModel, err := event.Scan(pkg.loaded)
	if err != nil {
		return Result{}, err
	}
	eventContent, err := event.RenderWith(eventModel, containerModel)
	if err != nil {
		return Result{}, err
	}

	modelModel, err := model.Scan(pkg.loaded)
	if err != nil {
		return Result{}, err
	}
	modelContent, err := model.Render(modelModel)
	if err != nil {
		return Result{}, err
	}

	result := Result{
		Path:           filepath.Join(pkg.Dir, OutputFile),
		Routes:         len(pkg.Routes),
		URLsPath:       filepath.Join(pkg.Dir, load.URLsFile),
		URLs:           namedRouteCount(pkg.Routes),
		ContainerPath:  filepath.Join(pkg.Dir, di.OutputFile),
		Components:     len(containerModel.Nodes),
		Config:         containerModel.Config != nil,
		ValidationPath: filepath.Join(pkg.Dir, validate.OutputFile),
		Validated:      len(validationModel.Types),

		BindingsPath: filepath.Join(pkg.Dir, form.OutputFile),
		Bindings:     len(bindingModel.Types),

		MigrationsPath: filepath.Join(pkg.Dir, migrate.OutputFile),
		Migrations:     len(migrationModel.Migrations),

		CommandsPath: filepath.Join(pkg.Dir, console.OutputFile),
		Commands:     len(commandModel.Commands),

		SchedulesPath: filepath.Join(pkg.Dir, scheduler.OutputFile),
		Schedules:     len(scheduleModel.Tasks),

		PoliciesPath: filepath.Join(pkg.Dir, policy.OutputFile),
		Policies:     len(policyModel.Policies),

		ViewsPath: filepath.Join(pkg.Dir, views.OutputFile),
		Views:     len(viewModel.Pages),

		EventsPath: filepath.Join(pkg.Dir, event.OutputFile),
		Events:     len(eventModel.Events),

		ModelsPath: filepath.Join(pkg.Dir, model.OutputFile),
		Models:     len(modelModel.Types),
	}

	result.Changed, err = syncFile(result.Path, routesContent, write)
	if err != nil {
		return Result{}, err
	}
	result.URLsChanged, err = syncFile(result.URLsPath, urlsContent, write)
	if err != nil {
		return Result{}, err
	}
	result.ContainerChanged, err = syncFile(result.ContainerPath, containerContent, write)
	if err != nil {
		return Result{}, err
	}
	result.ValidationChanged, err = syncFile(result.ValidationPath, validationContent, write)
	if err != nil {
		return Result{}, err
	}
	result.BindingsChanged, err = syncFile(result.BindingsPath, bindingContent, write)
	if err != nil {
		return Result{}, err
	}
	result.MigrationsChanged, err = syncFile(result.MigrationsPath, migrationContent, write)
	if err != nil {
		return Result{}, err
	}
	result.CommandsChanged, err = syncFile(result.CommandsPath, commandContent, write)
	if err != nil {
		return Result{}, err
	}
	result.SchedulesChanged, err = syncFile(result.SchedulesPath, scheduleContent, write)
	if err != nil {
		return Result{}, err
	}
	result.PoliciesChanged, err = syncFile(result.PoliciesPath, policyContent, write)
	if err != nil {
		return Result{}, err
	}
	result.ViewsChanged, err = syncFile(result.ViewsPath, viewContent, write)
	if err != nil {
		return Result{}, err
	}
	result.EventsChanged, err = syncFile(result.EventsPath, eventContent, write)
	if err != nil {
		return Result{}, err
	}
	result.ModelsChanged, err = syncFile(result.ModelsPath, modelContent, write)
	if err != nil {
		return Result{}, err
	}
	return result, nil
}

// syncFile makes path match want. A nil want means the file must not exist.
func syncFile(path string, want []byte, write bool) (bool, error) {
	existing, exists, err := readFile(path)
	if err != nil {
		return false, err
	}

	if want == nil {
		if !exists {
			return false, nil
		}
		if !write {
			return true, nil
		}
		return true, os.Remove(path)
	}
	if exists && bytes.Equal(existing, want) {
		return false, nil
	}
	if !write {
		return true, nil
	}
	return true, writeAtomic(path, want)
}

func readFile(path string) ([]byte, bool, error) {
	content, err := os.ReadFile(path)
	if err == nil {
		return content, true, nil
	}
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	return nil, false, err
}

func namedRouteCount(routes []Route) int {
	count := 0
	for _, route := range routes {
		if route.Name != "" {
			count++
		}
	}
	return count
}
