package load

// Names of the files emitted by the Bracket code generator.
const (
	RoutesFile     = "routes_gen.go"
	URLsFile       = "urls_gen.go"
	ContainerFile  = "container_gen.go"
	ValidateFile   = "validate_gen.go"
	BindFile       = "bind_gen.go"
	MigrationsFile = "migrations_gen.go"
	CommandsFile   = "commands_gen.go"
	SchedulesFile  = "schedules_gen.go"
	PoliciesFile   = "policies_gen.go"
	ViewsFile      = "views_gen.go"
	EventsFile     = "events_gen.go"
	ModelsFile     = "models_gen.go"
)

// Generated reports whether name is a Bracket-generated file.
func Generated(name string) bool {
	switch name {
	case RoutesFile, URLsFile, ContainerFile, ValidateFile, BindFile, MigrationsFile, CommandsFile, SchedulesFile, PoliciesFile, ViewsFile, EventsFile:
		return true
	default:
		return false
	}
}
