package main

// CreateUser is the validated request body for POST /users. bracket generate
// reads the validate tags and emits a Validate method in validate_gen.go.
type CreateUser struct {
	Name    string   `json:"name" form:"name" validate:"required,min=2"`
	Email   string   `json:"email" form:"email" validate:"required,email"`
	Address *Address `json:"address" validate:"nested"`
}

// Address is an optional nested value. It is only validated when present, and
// its errors are reported with an "address." field prefix.
type Address struct {
	City string `json:"city" validate:"required,min=2"`
	Zip  string `json:"zip" validate:"required,len=5"`
}
