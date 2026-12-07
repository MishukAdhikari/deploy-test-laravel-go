package todos

import (
	"context"
	"net/http"

	"app/jobs"
	"app/models"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

func Index(r *web.Request) *web.Response {
	todos, err := model.Query[models.Todo]().Latest("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Todos", inertia.Props{"todos": todos})
}

type NewTodo struct {
	Title string `json:"title"`
}

func (f *NewTodo) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Title, rule.Required, rule.Max(255)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewTodo]()
	if err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		todo := models.Todo{Title: form.Title}
		if err := model.Create(ctx, &todo); err != nil {
			return err
		}
		_, err := queue.Dispatch(ctx, jobs.ProcessTodo{TodoID: todo.ID})
		return err
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/").WithStatus(http.StatusSeeOther)
}

func Update(r *web.Request) *web.Response {
	todo, err := model.FromRoute[models.Todo](r, "todo")
	if err != nil {
		return web.Fail(err)
	}
	if _, err := db.Exec(r, "UPDATE todos SET completed = NOT completed WHERE id = ?", todo.ID); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/").WithStatus(http.StatusSeeOther)
}

func Destroy(r *web.Request) *web.Response {
	todo, err := model.FromRoute[models.Todo](r, "todo")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &todo); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/").WithStatus(http.StatusSeeOther)
}
