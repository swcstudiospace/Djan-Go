# Djan-GO Porting Guide

This guide describes how to port Django components to Djan-GO, our Go implementation of the Django framework.

## Overview

Djan-GO aims to be a faithful port of Django to Go, providing a familiar experience for Django developers while leveraging Go's performance and concurrency benefits. This guide will help you understand how to port your Django applications to Djan-GO.

## Models

Django models can be ported to Djan-GO models by creating equivalent Go structs with GORM tags:

### Django Model
```python
class User(models.Model):
    username = models.CharField(max_length=255, unique=True)
    email = models.EmailField(unique=True)
    is_active = models.BooleanField(default=True)
    created_at = models.DateTimeField(auto_now_add=True)
    updated_at = models.DateTimeField(auto_now=True)
```

### Djan-GO Equivalent
```go
type User struct {
    models.Model
    Username  string    `json:"username" gorm:"unique;index"`
    Email     string    `json:"email" gorm:"unique;index"`
    IsActive  bool      `json:"is_active" gorm:"default:true"`
    CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
    UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}
```

## Views

Django views can be ported to Djan-GO views by creating equivalent Go handlers:

### Django View
```python
def user_detail(request, user_id):
    user = get_object_or_404(User, pk=user_id)
    return render(request, 'users/detail.html', {'user': user})
```

### Djan-GO Equivalent
```go
func UserDetail(c *views.Context) error {
    userID := c.Param("user_id")
    
    var user models.User
    if err := c.DB.First(&user, userID).Error; err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return c.NotFound("User not found")
        }
        return err
    }
    
    return c.Render("users/detail.html", map[string]interface{}{
        "user": user,
    })
}
```

## URL Patterns

Django URL patterns can be ported to Djan-GO URL patterns:

### Django URLs
```python
urlpatterns = [
    path('users/', views.user_list, name='user_list'),
    path('users/<int:user_id>/', views.user_detail, name='user_detail'),
    path('users/create/', views.user_create, name='user_create'),
]
```

### Djan-GO Equivalent
```go
func RegisterURLs(r *urls.Router) {
    r.Get("/users/", views.UserList, "user_list")
    r.Get("/users/:user_id/", views.UserDetail, "user_detail")
    r.Get("/users/create/", views.UserCreate, "user_create")
    r.Post("/users/create/", views.UserCreatePost, "user_create_post")
}
```

## Forms

Django forms can be ported to Djan-GO forms:

### Django Form
```python
class UserForm(forms.ModelForm):
    class Meta:
        model = User
        fields = ['username', 'email', 'is_active']
        widgets = {
            'username': forms.TextInput(attrs={'class': 'form-control'}),
            'email': forms.EmailInput(attrs={'class': 'form-control'}),
        }
```

### Djan-GO Equivalent
```go
type UserForm struct {
    forms.ModelForm
    Model *models.User
    
    Username forms.Field
    Email    forms.Field
    IsActive forms.Field
}

func NewUserForm(user *models.User) *UserForm {
    form := &UserForm{
        Model: user,
    }
    
    form.Username = forms.NewTextField("username", &forms.WidgetOptions{
        Class: "form-control",
    })
    
    form.Email = forms.NewEmailField("email", &forms.WidgetOptions{
        Class: "form-control",
    })
    
    form.IsActive = forms.NewBooleanField("is_active", nil)
    
    return form
}
```

## Templates

Django templates can be ported to Djan-GO templates:

### Django Template
```html
{% extends "base.html" %}

{% block content %}
<h1>{{ user.username }}</h1>
<p>Email: {{ user.email }}</p>
<p>Status: {% if user.is_active %}Active{% else %}Inactive{% endif %}</p>
{% endblock %}
```

### Djan-GO Equivalent
```html
{% extends "base.html" %}

{% block content %}
<h1>{{ .user.Username }}</h1>
<p>Email: {{ .user.Email }}</p>
<p>Status: {% if .user.IsActive %}Active{% else %}Inactive{% endif %}</p>
{% endblock %}
```

## Middleware

Django middleware can be ported to Djan-GO middleware:

### Django Middleware
```python
class SimpleMiddleware:
    def __init__(self, get_response):
        self.get_response = get_response

    def __call__(self, request):
        # Code to be executed for each request before the view is called
        response = self.get_response(request)
        # Code to be executed for each request/response after the view is called
        return response
```

### Djan-GO Equivalent
```go
type SimpleMiddleware struct {
    Next http.Handler
}

func (m *SimpleMiddleware) ServeHTTP(w http.ResponseWriter, r *http.Request) {
    // Code to be executed for each request before the view is called
    m.Next.ServeHTTP(w, r)
    // Code to be executed for each request/response after the view is called
}

func NewSimpleMiddleware() middleware.Middleware {
    return func(next http.Handler) http.Handler {
        return &SimpleMiddleware{Next: next}
    }
}
```

## Settings

Django settings can be ported to Djan-GO settings:

### Django Settings
```python
# settings.py
DEBUG = True
SECRET_KEY = 'your-secret-key'
ALLOWED_HOSTS = ['localhost', '127.0.0.1']

INSTALLED_APPS = [
    'django.contrib.admin',
    'django.contrib.auth',
    'django.contrib.contenttypes',
    'django.contrib.sessions',
    'django.contrib.messages',
    'django.contrib.staticfiles',
    'myapp',
]

MIDDLEWARE = [
    'django.middleware.security.SecurityMiddleware',
    'django.contrib.sessions.middleware.SessionMiddleware',
    'django.middleware.common.CommonMiddleware',
    'django.middleware.csrf.CsrfViewMiddleware',
    'django.contrib.auth.middleware.AuthenticationMiddleware',
    'django.contrib.messages.middleware.MessageMiddleware',
    'django.middleware.clickjacking.XFrameOptionsMiddleware',
]

DATABASES = {
    'default': {
        'ENGINE': 'django.db.backends.sqlite3',
        'NAME': BASE_DIR / 'db.sqlite3',
    }
}
```

### Djan-GO Equivalent
```go
// settings.go
package settings

import (
    "github.com/spectrumwebco/django-go/src/core/settings"
)

func init() {
    settings.Debug = true
    settings.SecretKey = "your-secret-key"
    settings.AllowedHosts = []string{"localhost", "127.0.0.1"}
    
    settings.InstalledApps = []string{
        "admin",
        "auth",
        "contenttypes",
        "sessions",
        "messages",
        "staticfiles",
        "myapp",
    }
    
    settings.Middleware = []string{
        "security.SecurityMiddleware",
        "sessions.SessionMiddleware",
        "common.CommonMiddleware",
        "csrf.CsrfViewMiddleware",
        "auth.AuthenticationMiddleware",
        "messages.MessageMiddleware",
        "clickjacking.XFrameOptionsMiddleware",
    }
    
    settings.Databases = map[string]settings.DatabaseConfig{
        "default": {
            Engine: "sqlite3",
            Name:   "db.sqlite3",
        },
    }
}
```

## Admin

Django admin can be ported to Djan-GO admin:

### Django Admin
```python
from django.contrib import admin
from .models import User

@admin.register(User)
class UserAdmin(admin.ModelAdmin):
    list_display = ('username', 'email', 'is_active')
    list_filter = ('is_active',)
    search_fields = ('username', 'email')
```

### Djan-GO Equivalent
```go
package admin

import (
    "github.com/spectrumwebco/django-go/src/admin"
    "github.com/spectrumwebco/myapp/models"
)

func init() {
    userAdmin := admin.NewModelAdmin(&models.User{})
    userAdmin.ListDisplay = []string{"Username", "Email", "IsActive"}
    userAdmin.ListFilter = []string{"IsActive"}
    userAdmin.SearchFields = []string{"Username", "Email"}
    
    admin.Register(&models.User{}, userAdmin)
}
```

## Migrations

Django migrations can be ported to Djan-GO migrations:

### Django Migration
```python
from django.db import migrations, models

class Migration(migrations.Migration):
    initial = True
    
    dependencies = []
    
    operations = [
        migrations.CreateModel(
            name='User',
            fields=[
                ('id', models.AutoField(auto_created=True, primary_key=True, serialize=False, verbose_name='ID')),
                ('username', models.CharField(max_length=255, unique=True)),
                ('email', models.EmailField(max_length=254, unique=True)),
                ('is_active', models.BooleanField(default=True)),
                ('created_at', models.DateTimeField(auto_now_add=True)),
                ('updated_at', models.DateTimeField(auto_now=True)),
            ],
        ),
    ]
```

### Djan-GO Equivalent
```go
package migrations

import (
    "github.com/spectrumwebco/django-go/src/db/migrations"
    "gorm.io/gorm"
)

func init() {
    migrations.Register(&migrations.MigrationFunc{
        Name: "20230101000000_create_user_table",
        Up: func(db *gorm.DB) error {
            return db.AutoMigrate(&models.User{})
        },
        Down: func(db *gorm.DB) error {
            return db.Migrator().DropTable("users")
        },
    })
}
```

## Authentication

Django authentication can be ported to Djan-GO authentication:

### Django Authentication
```python
from django.contrib.auth import authenticate, login, logout

def login_view(request):
    if request.method == 'POST':
        username = request.POST['username']
        password = request.POST['password']
        user = authenticate(request, username=username, password=password)
        if user is not None:
            login(request, user)
            return redirect('home')
        else:
            return render(request, 'login.html', {'error': 'Invalid credentials'})
    return render(request, 'login.html')
```

### Djan-GO Equivalent
```go
func LoginView(c *views.Context) error {
    if c.Request().Method == "POST" {
        username := c.FormValue("username")
        password := c.FormValue("password")
        
        user, err := auth.Authenticate(username, password)
        if err == nil {
            auth.Login(c, user)
            return c.Redirect("home")
        } else {
            return c.Render("login.html", map[string]interface{}{
                "error": "Invalid credentials",
            })
        }
    }
    
    return c.Render("login.html", nil)
}
```

## Conclusion

This guide provides a basic overview of how to port Django components to Djan-GO. While Djan-GO aims to be a faithful port of Django, there are some differences due to the nature of Go as a language. However, the overall structure and concepts remain the same, making it easy for Django developers to transition to Djan-GO.

For more detailed information, please refer to the [Djan-GO documentation](https://github.com/spectrumwebco/django-go/docs).
