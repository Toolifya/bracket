package main

//go:generate go run ../../cmd/bracket generate .

// Every route below is collected by "bracket generate" and emitted as a
// static registration function. There is no runtime reflection.
//
//bracket:route GET / -> Home
//bracket:route GET /health -> Health name=health
//bracket:route GET /users/{id} -> users.Show name=user.show
//bracket:route POST /users -> users.Create requireJSON
//bracket:route POST /users/form -> users.CreateForm
//bracket:route GET /files/{path...} -> Files name=file
//bracket:route GET /events -> EventCount
//bracket:route GET /stream -> Progress
//bracket:route GET /ws -> WebSocket
//bracket:route GET /sign -> Sign
//bracket:route GET /media/{path...} -> Media name=media requireSignedURL
//bracket:route POST /features -> FeatureDemo requireJSON
//bracket:route GET /search -> Search
//bracket:route POST /uploads -> Upload
//bracket:route POST /uploads/gallery -> Gallery
//bracket:route GET /metrics -> Metrics
