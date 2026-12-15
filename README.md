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
    "github.com/Devon-Henry/go-validation/strings"
)
```

## Body

Add a `Rules` method to the request struct. `Validate` decodes the JSON body into that type, then runs the method.

```go
type CreateUser struct {
    Email string `json:"email"`
    Age   int    `json:"age"`
    Admin bool   `json:"admin"`
}

func (u *CreateUser) Rules() validation.Rules {
    return validation.For(u,
        strings.Field("email", &u.Email, strings.Required, strings.MaxLength(255)),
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

func (p *Profile) Rules() validation.Rules {
    return validation.For(p,
        strings.Field("name", &p.Name, strings.Required),
        strings.Field("address.city", &p.Address.City, strings.Required, strings.MaxLength(100)),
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

func (l *Login) Rules() validation.Rules {
    return validation.For(l,
        strings.Field("email", &l.Email, strings.Required),
        strings.Field("password", &l.Password, validation.When(!l.SSO, strings.Required)),
    )
}
```

With `"sso": true`, an empty password is allowed. With `"sso": false`, password is required.

`Required` rejects the zero value: an empty string, `0`, or `false`. A nil pointer is also empty.

## Path

Path values are strings. `Path` reads one parameter and runs the string rules you pass. For a route such as `/orgs/{orgID}`:

```go
func getOrg(w http.ResponseWriter, r *http.Request) {
    orgID, err := validation.Path(r, "orgID", strings.Required, strings.IsUUID)
    if err != nil {
        http.Error(w, err.Error(), http.StatusUnprocessableEntity)
        return
    }
    id, _ := uuid.Parse(orgID) // strings.IsUUID already accepted this value
    
}
```

`IsUUID` only accepts or rejects the string. Parse it into a `uuid.UUID` afterward. The parse error can be ignored: the same check already passed.

## Query

Query parameters are strings too. `Query` checks one parameter at a time.

```go
func listUsers(w http.ResponseWriter, r *http.Request) {
    raw, err := validation.Query(r, "limit", strings.Required, strings.IsInt)
    if err != nil {
        http.Error(w, err.Error(), http.StatusUnprocessableEntity)
        return
    }
    limit, _ := strconv.Atoi(raw) // strings.IsInt already accepted this value
    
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

- `strings.Required`
- `strings.MinLength(n)`, `strings.MaxLength(n)`, counted in characters
- `strings.Contains([]string{"admin", "member"})`
- `strings.IsInt`, `strings.IsFloat`, `strings.IsUUID`

Int fields:

- `ints.Required`, `ints.Min(n)`, `ints.Max(n)`

Bool fields:

- `bools.Required`

## Your own rules

A rule is a function. `strings.StringRule` is `func(*string) error`, `ints.IntRule` is `func(*int) error`, and `bools.BoolRule` is `func(*bool) error`. `Path` and `Query` take `func(*string) error`, the same signature as `StringRule`.

Anything with that signature can sit next to the built-in rules:

```go
func IsEmail(value *string) error {
    if value == nil || !stdstrings.Contains(*value, "@") {
        return errors.New("must be an email")
    }
    return nil
}

strings.Field("email", &u.Email, strings.Required, IsEmail)

email, err := validation.Query(r, "email", strings.Required, IsEmail)
```

`stdstrings` is the standard library `strings` package, imported under another name so it does not clash with this package. Return an `error` for a failure and `nil` when the value is fine. The field or parameter name is added for you.
