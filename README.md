# go-validation

Validate an HTTP request in one call. A JSON body is decoded into a struct and checked against that struct's rules. A path value or query parameter is a string, checked with the string rules you pass in.

```
go get github.com/Devon-Henry/go-validation
```

```go
import (
    "github.com/Devon-Henry/go-validation"
    "github.com/Devon-Henry/go-validation/bools"
    "github.com/Devon-Henry/go-validation/ints"
    "github.com/Devon-Henry/go-validation/vstrings"
)
```

## Body

Add a `Rules(context.Context)` method to the request struct. `Validate` decodes the JSON body into that type, then calls the method with `r.Context()`. Name the parameter `_` when the rules do not use it. `context` is the standard library package.

```go
type CreateUser struct {
    Email string `json:"email"`
    Age   int    `json:"age"`
    Admin bool   `json:"admin"`
}

func (u *CreateUser) Rules(_ context.Context) validation.Rules {
    return validation.For(u,
        vstrings.Field("email", &u.Email, vstrings.Required, vstrings.IsEmail, vstrings.MaxLength(255)),
        ints.Field("age", &u.Age, ints.Required, ints.Min(18), ints.Max(120)),
        bools.Field("admin", &u.Admin, bools.Required),
    )
}

func createUser(w http.ResponseWriter, r *http.Request) {
    user, err := validation.Validate[CreateUser](r)
    if err != nil {
        // user is still returned; err describes what failed
        http.Error(w, err.Error(), http.StatusUnprocessableEntity)
        return
    }
    // user.Email, user.Age, and user.Admin have passed their rules
}
```

`Field` takes the name that should appear in the error, a pointer to the field, and the rules for that field. The name is yours to choose. `email` matches the JSON key in the example above.

A nested field is another line in the same `For` call. Point it at the inner value and prefix the name:

```go
type Profile struct {
    Name string `json:"name"`
    Address struct {
        City string `json:"city"`
    } `json:"address"`
}

func (p *Profile) Rules(_ context.Context) validation.Rules {
    return validation.For(p,
        vstrings.Field("name", &p.Name, vstrings.Required),
        vstrings.Field("address.city", &p.Address.City, vstrings.Required, vstrings.MaxLength(100)),
    )
}
```

`When` runs a rule only when its condition is true. The condition is read when `Rules` runs, which is after the body has been decoded.

```go
type Login struct {
    Email    string `json:"email"`
    Password string `json:"password"`
    SSO      bool   `json:"sso"`
}

func (l *Login) Rules(_ context.Context) validation.Rules {
    return validation.For(l,
        vstrings.Field("email", &l.Email, vstrings.Required, vstrings.IsEmail),
        vstrings.Field("password", &l.Password, validation.When(!l.SSO, vstrings.Required)),
    )
}
```

With `"sso": true`, an empty password is allowed. With `"sso": false`, password is required.

`Required` rejects the zero value: an empty string, `0`, or `false`. A nil pointer is also empty.

## Context

The context on `Rules` is the request context. A rule can close over it and query a database or call another service. The rule function stays `func(*string) error`, `func(*int) error`, or `func(*bool) error`.

```go
func (u *CreateUser) Rules(ctx context.Context) validation.Rules {
    return validation.For(u,
        vstrings.Field("email", &u.Email, vstrings.Required, vstrings.IsEmail, emailFree(ctx)),
    )
}

func emailFree(ctx context.Context) vstrings.StringRule {
    return func(value *string) error {
        taken, err := users.EmailTaken(ctx, *value)
        if err != nil {
            return err
        }
        if taken {
            return errors.New("is already registered")
        }
        return nil
    }
}
```

`Query` and `Path` take their rules as arguments. Close over `r.Context()` at the call site:

```go
email, err := validation.Query(r, "email", vstrings.Required, vstrings.IsEmail, emailFree(r.Context()))
```

An error from the query is recorded on that field, the same as any other failed rule.

A rule that queries a database or calls another service runs inside validation. The request waits for that call, and the call ends when the request context is cancelled. Length, range, and format rules stay in process. Reach out when the check needs data that is not on the request, such as whether an email is already registered.

## Path

Path values are strings. `Path` reads one parameter and runs the string rules you pass. For a route such as `/orgs/{orgID}`:

```go
func getOrg(w http.ResponseWriter, r *http.Request) {
    orgID, err := validation.Path(r, "orgID", vstrings.Required, vstrings.IsUUID)
    if err != nil {
        http.Error(w, err.Error(), http.StatusUnprocessableEntity)
        return
    }
    id, _ := uuid.Parse(orgID) // vstrings.IsUUID already accepted this value
    
}
```

`IsUUID` only accepts or rejects the string. Parse it into a `uuid.UUID` afterward. The parse error can be ignored: the same check already passed.

## Query

Query parameters are strings too. `Query` checks one parameter at a time.

```go
func listUsers(w http.ResponseWriter, r *http.Request) {
    raw, err := validation.Query(r, "limit", vstrings.Required, vstrings.IsInt)
    if err != nil {
        http.Error(w, err.Error(), http.StatusUnprocessableEntity)
        return
    }
    limit, _ := strconv.Atoi(raw) // vstrings.IsInt already accepted this value
    
}
```

`GET /users?limit=20` passes. `GET /users?limit=nope` fails `IsInt`. Convert the string yourself once the rule has passed. `Atoi` cannot fail here, because `IsInt` already accepted the value.

## Errors

A failed rule is a `validation.Errors` value, one entry per failure:

```go
var errs validation.Errors
if errors.As(err, &errs) {
    for _, fe := range errs {
        fmt.Println(fe.Field, fe.Message)
    }
}
```

```json
{"errors":[{"field":"email","message":"is required"},{"field":"age","message":"must be at least 18"}]}
```

`Error()` joins those messages as `email: is required`. A JSON decode failure or a path value that is simply missing as a Go error is a plain `error`, not a `validation.Errors` list.

## Rules

String fields, and every path or query value:

- `vstrings.Required`
- `vstrings.MinLength(n)`, `vstrings.MaxLength(n)`, counted in characters
- `vstrings.Contains([]string{"admin", "member"})`
- `vstrings.IsEmail`
- `vstrings.IsInt`, `vstrings.IsFloat`, `vstrings.IsUUID`

Int fields:

- `ints.Required`, `ints.Min(n)`, `ints.Max(n)`

Bool fields:

- `bools.Required`

## Your own rules

A rule is a function with signature `func(*string) error`, `func(*int) error`, or `func(*bool) error`.

Path and Query only accept string rules.

Anything with that signature can sit next to the built-in rules. Close over the context from `Rules` or from `r.Context()` when the check needs the request. See [Context](#context).

```go
func BlockedDomain(value *string) error {
    if value == nil || strings.HasSuffix(*value, "@blocked.test") {
        return errors.New("must use a different domain")
    }
    return nil
}

vstrings.Field("email", &u.Email, vstrings.Required, vstrings.IsEmail, BlockedDomain)

email, err := validation.Query(r, "email", vstrings.Required, vstrings.IsEmail, BlockedDomain)
```

`strings` here is the standard library package. Return an `error` for a failure and `nil` when the value is fine. The field or parameter name is added for you.
