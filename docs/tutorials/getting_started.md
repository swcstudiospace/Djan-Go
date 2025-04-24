# Getting Started with Django-Go

This tutorial will guide you through setting up a basic Django-Go project.

## Installation

First, install Django-Go using Go modules:

```bash
go get github.com/spectrumwebco/django-go
```

## Creating a Project

Create a new directory for your project:

```bash
mkdir myproject
cd myproject
```

Initialize a Go module:

```bash
go mod init myproject
```

Create a main.go file:

```go
package main

import (
    "github.com/spectrumwebco/django-go/src/core"
    "github.com/spectrumwebco/django-go/src/core/settings"
)

func main() {
    // Initialize Django-Go
    app := core.NewApp(settings.Config{
        Debug:        true,
        SecretKey:    "your-secret-key",
        AllowedHosts: []string{"localhost"},
        Database: settings.Database{
            Engine:   "sqlite",
            Name:     "db.sqlite3",
        },
        InstalledApps: []string{
            "github.com/spectrumwebco/django-go/src/admin",
            "github.com/spectrumwebco/django-go/src/auth",
            "myproject/apps/myapp",
        },
        Middleware: []string{
            "github.com/spectrumwebco/django-go/src/http/middleware.SessionMiddleware",
            "github.com/spectrumwebco/django-go/src/http/middleware.AuthenticationMiddleware",
            "github.com/spectrumwebco/django-go/src/http/middleware.CSRFMiddleware",
        },
    })
    
    // Start the server
    app.Run(":8000")
}
```

## Creating an App

Create a directory structure for your app:

```bash
mkdir -p apps/myapp
```

Create a models.go file in your app:

```go
package myapp

import (
    "github.com/spectrumwebco/django-go/src/core/models"
    "time"
)

type Question struct {
    models.Model
    QuestionText string    `gorm:"size:200"`
    PublishDate  time.Time
}

type Choice struct {
    models.Model
    QuestionID   uint
    Question     Question `gorm:"foreignKey:QuestionID"`
    ChoiceText   string   `gorm:"size:200"`
    Votes        int
}
```

Create a views.go file in your app:

```go
package myapp

import (
    "github.com/gin-gonic/gin"
    "github.com/spectrumwebco/django-go/src/core/http"
    "github.com/spectrumwebco/django-go/src/core/db"
)

func IndexView(c *gin.Context) {
    var questions []Question
    db.GetDB().Order("publish_date desc").Limit(5).Find(&questions)
    
    http.RenderTemplate(c, "myapp/index.html", gin.H{
        "latest_question_list": questions,
    })
}

func DetailView(c *gin.Context) {
    id := c.Param("id")
    var question Question
    
    if err := db.GetDB().First(&question, id).Error; err != nil {
        http.NotFound(c)
        return
    }
    
    http.RenderTemplate(c, "myapp/detail.html", gin.H{
        "question": question,
    })
}
```

Create a urls.go file in your app:

```go
package myapp

import (
    "github.com/spectrumwebco/django-go/src/core/urls"
)

func GetURLPatterns() *urls.Router {
    router := urls.NewRouter()
    router.Add("/", IndexView)
    router.Add("/<int:id>/", DetailView)
    router.Add("/<int:id>/results/", ResultsView)
    router.Add("/<int:id>/vote/", VoteView)
    return router
}
```

## Creating Templates

Create a templates directory in your app:

```bash
mkdir -p apps/myapp/templates/myapp
```

Create an index.html template:

```html
<!DOCTYPE html>
<html>
<head>
    <title>Polls</title>
</head>
<body>
    <h1>Latest Questions</h1>
    {{ if .latest_question_list }}
        <ul>
        {{ range .latest_question_list }}
            <li><a href="/{{ .ID }}/">{{ .QuestionText }}</a></li>
        {{ end }}
        </ul>
    {{ else }}
        <p>No polls are available.</p>
    {{ end }}
</body>
</html>
```

## Running Migrations

Create a migrations directory in your app:

```bash
mkdir -p apps/myapp/migrations
```

Run migrations to create the database schema:

```bash
go run main.go migrate
```

## Running the Development Server

Start the development server:

```bash
go run main.go runserver
```

Visit http://localhost:8000/ in your browser to see your application.

## Next Steps

- Learn about [models and the ORM](../api/models.md)
- Explore [views and templates](../api/views.md)
- Set up the [admin interface](../api/admin.md)
- Add [authentication](../api/auth.md) to your app
