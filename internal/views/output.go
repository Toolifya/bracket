package views

const (
	// OutputFile is the generated view file name inside each package.
	OutputFile = "views_gen.go"

	// RootDir is the fixed directory that contains layout, pages and partials.
	RootDir = "views"

	// LayoutFile is the layout template relative to the package directory.
	LayoutFile = RootDir + "/layout.html"

	// PartialsDir is the partial template directory relative to the package
	// directory.
	PartialsDir = RootDir + "/partials"

	// Reserved identifiers are emitted by the generated file.
	NewFunc     = "NewViews"
	NewFuncWith = "NewViewsWith"
	FilesIdent  = "bracketViewFiles"
)
