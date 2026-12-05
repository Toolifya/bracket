# Nasıl yapılır

Bu bölüm, sık sorulan kullanım desenlerini derlenebilir örneklerle gösterir.

## Container'daki controller'ı route'a bağlama

```go
//bracket:inject
type TodoController struct {
	Store *TodoStore
}

//bracket:route GET /todos -> @TodoController.Index
func (c *TodoController) Index(ctx *http.Context) error {
	return ctx.JSON(http.StatusOK, c.Store.All())
}
```

`bracket generate`, pakette `@Controller.Method` varsa `RegisterRoutesWith(router, container)` üretir. `main` içinde container zaten kurulduysa onu kullanın:

```go
container, err := NewContainer()
if err != nil {
	return err
}

router := http.NewRouter()
RegisterRoutesWith(router, container)
```

`RegisterRoutes(router)` de çalışır; container'ı kendisi `NewContainer()` ile oluşturur ve hata durumunda panic eder.

## Container komutunu bağlama

```go
//bracket:inject
type App struct {
	Store *TodoStore
}

//bracket:command seed -> @App.Seed
func (a *App) Seed(ctx context.Context, args []string) error {
	return a.Store.Seed(ctx)
}
```

Container komutu varsa `Commands` yerine `CommandsWith(container)` üretilir:

```go
container, err := NewContainer()
if err != nil {
	return err
}
if err := console.Run(ctx, CommandsWith(container), os.Args[1:]); err != nil {
	return err
}
```

Düz komutlar (`//bracket:command greet`) değişmeden çalışır; ikisi karışık kullanılabilir.

## Container task, policy ve listener bağlama

`//bracket:schedule`, `//bracket:policy` ve `//bracket:listener` de `@Controller.Method` kabul eder:

```go
//bracket:inject
type App struct {
	Store *TodoStore
}

//bracket:schedule cleanup 0 3 * * * -> @App.Cleanup
func (a *App) Cleanup(ctx context.Context) error {
	return a.Store.Purge(ctx)
}

//bracket:policy admin -> @App.Admin
func (a *App) Admin(ctx context.Context, user *auth.User) error {
	return a.Store.RequireAdmin(ctx, user)
}

//bracket:listener user.registered -> @App.OnRegistered
func (a *App) OnRegistered(ctx context.Context, event *UserRegistered) error {
	return a.Store.Welcome(ctx, event.Email)
}
```

Container içerdiklerinde sırasıyla `SchedulesWith(container)`, `PoliciesWith(container)` / `CheckPolicyWith(ctx, container, user, name)` ve `NewEventsWith(container)` üretilir.

## HTML hata sayfası

```go
kernel.SetErrorHandler(http.HTMLErrorHandler)
```

- 4xx mesajları kaçışlanmış HTML olarak gösterilir.
- Doğrulama hataları `<ul>` listesine dönüşür.
- 5xx yanıtlarında iç hata ayrıntısı gösterilmez.

## Problem Details (RFC 9457)

```go
kernel.SetErrorHandler(http.ProblemHandler)

return http.NewProblem(http.StatusConflict, "Conflict", "already exists").
	WithExtension("code", "duplicate")
```

## JSON API'de CSRF'i atlama

```go
api := router.Group("/api", sessions.Middleware(), middleware.CSRFWith(middleware.CSRFConfig{
	Except: []string{"/api/*"},
}))
```

`Except` girdisi tam yol veya `/*` ile biten önek muafiyetidir. Bu örnekte grup öneki `/api` olduğu için etkin yol `/api/*` olur.

## Doğrulama hata anahtarları

Hata anahtarı sırası:

1. `json` etiketi
2. `form` etiketi
3. Go alan adı

```go
type CreateUser struct {
	Title string `form:"title" validate:"required"`
}
```

Bu alan için hata anahtarı `title` olur.

## Zorunlu sayısal alan

`required` olmayan alanlarda diğer kurallar yalnızca alan sıfır/boş değilse çalışır:

```go
type Page struct {
	// 0 için de min uygulanmasını istiyorsanız required ekleyin.
	Size int `json:"size" validate:"required,min=1"`
}
```
