package http

// BindQuery binds the URL query string into target using the generated
// BindForm method, then runs target.Validate when target implements Validator.
// Types opt in with form struct tags. The request body is not read.
func (c *Context) BindQuery(target any) error {
	if c == nil {
		return ErrNilContext
	}
	if c.Request == nil {
		return ErrNilRequest
	}
	if c.Request.URL == nil {
		return BadRequest("request URL is missing")
	}
	binder, ok := target.(FormBinder)
	if !ok {
		return Internal("query binding is not generated for the request type").With(ErrNoFormBinder)
	}
	if err := binder.BindForm(c.Request.URL.Query()); err != nil {
		return err
	}
	if validator, ok := target.(Validator); ok {
		return validator.Validate()
	}
	return nil
}
