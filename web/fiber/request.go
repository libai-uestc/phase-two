package main

import (
	"fmt"
	"libai/go/phase-two/web/idl"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"google.golang.org/protobuf/proto"
)

func uri(app *fiber.App) {
	app.Get("/student", func(ctx fiber.Ctx) error {
		a := ctx.Query("name")
		b := ctx.Query("addr", "China")
		c := ctx.Query("age")
		return ctx.SendString(a + " live in " + b + " age is " + c)
	})

	app.Get("/student", func(ctx fiber.Ctx) error {
		a := ctx.Query("name")
		b := ctx.Query("addr", "China")
		c := ctx.Query("age")
		return ctx.SendString(a + " live in " + b + " age is " + c)
	})

	app.Get("/student2", func(ctx fiber.Ctx) error {
		args := ctx.Queries()
		return ctx.SendString(args["name"] + " live in " + args["addr"] + " age is " + args["age"])
	})
}

func restful(app *fiber.App) {
	app.Get("/student/:name/+/*", func(ctx fiber.Ctx) error {
		name, _ := url.QueryUnescape(ctx.Params("name"))
		addr, _ := url.QueryUnescape(ctx.Params("+"))
		age, _ := url.QueryUnescape(ctx.Params("*"))
		return ctx.SendString(name + " live in " + addr + " age is " + age)
	})
	app.Get("/school/:school", func(ctx fiber.Ctx) error {
		a, _ := url.QueryUnescape(ctx.Params("school", "UESTC"))
		return ctx.SendString("school is " + a)
	})
	app.Get("/location/:longitude.:latitude", func(ctx fiber.Ctx) error {
		longitude, _ := url.QueryUnescape(ctx.Params("longitude"))
		latitude, _ := url.QueryUnescape(ctx.Params("latitude"))
		return ctx.SendString("longitude is " + longitude + " latitude is " + latitude)
	})
	app.Get("/size/:min-:max", func(ctx fiber.Ctx) error {
		min, _ := url.QueryUnescape(ctx.Params("min"))
		max, _ := url.QueryUnescape(ctx.Params("latitude"))
		return ctx.SendString("size is " + min + " to " + max)
	})
}

func postForm(app *fiber.App) {
	app.Post("/student/form", func(ctx fiber.Ctx) error {
		name := ctx.FormValue("username")
		addr := ctx.FormValue("addr", "China")
		return ctx.SendString(name + " live in " + addr)
	})
}

type Student struct {
	Name    string `form:"username" uri:"user" json:"name" xml:"user" validate:"required"`
	Address string `form:"addr" uri:"addr" json:"addr" xml:"addr" validate:"required"`
}

func postJson(app *fiber.App) {
	app.Post("/student/json", func(ctx fiber.Ctx) error {
		var stu idl.Student
		if err := proto.Unmarshal(ctx.Request().Body(), &stu); err == nil {
			name := stu.Name
			addr := stu.Address
			return ctx.SendString(name + " live in " + addr)
		} else {
			return err
		}
	})
}

func postProtobuf(app *fiber.App) {
	app.Post("/student/pb", func(ctx fiber.Ctx) error {
		var stu idl.Student
		if err := proto.Unmarshal(ctx.Request().Body(), &stu); err == nil {
			name := stu.Name
			addr := stu.Address
			return ctx.SendString(name + " live in " + addr)
		} else {
			return err
		}
	})
}

func upload_file(app *fiber.App) {
	app.Post("/upload", func(ctx fiber.Ctx) error {
		file, err := ctx.FormFile("file")
		if err != nil {
			fmt.Printf("get file error %v\n", err)
			return fiber.NewError(http.StatusInternalServerError, "upload file failed")
		}
		if err = ctx.SaveFile(file, fmt.Sprintf("./data/%s", file.Filename)); err != nil {
			return fiber.NewError(http.StatusInternalServerError, fmt.Sprintf("save file to %s failed: %v\n", "./data/"+file.Filename, err))
		}
		return ctx.SendString(file.Filename)
	})
}

func upload_multi_file(app *fiber.App) {
	app.Post("/upload_files", func(ctx fiber.Ctx) error {
		form, err := ctx.MultipartForm()
		if err != nil {
			return fiber.NewError(http.StatusBadRequest, err.Error())
		}
		files := form.File["files"]
		for _, file := range files {
			ctx.SaveFile(file, "./data/"+file.Filename)
		}
		return ctx.SendString("upload " + strconv.Itoa(len(files)) + " files")
	})
}

func formBind(app *fiber.App) {
	app.Post("/stu/form", func(ctx fiber.Ctx) error {
		var stu Student
		if err := ctx.Bind().Form(&stu); err != nil {
			fmt.Println(err)
			return fiber.NewError(http.StatusBadRequest, "parse paramter failed")
		} else {
			return ctx.SendString(stu.Name + " live in " + stu.Address)
		}
	})
}

func jsonBind(app *fiber.App) {
	app.Post("/stu/json", func(ctx fiber.Ctx) error {
		var stu Student
		if err := ctx.Bind().JSON(&stu); err != nil {
			fmt.Println(err)
			return fiber.NewError(http.StatusBadRequest, "parse paramter failed")
		} else {
			return ctx.SendString(stu.Name + " live in " + stu.Address)
		}
	})
}

func uriBind(app *fiber.App) {
	app.Get("/stu/uri/:user/:addr", func(ctx fiber.Ctx) error {
		var stu Student
		if err := ctx.Bind().URI(&stu); err != nil {
			fmt.Println(err)
			return fiber.NewError(http.StatusBadRequest, "parse paramter failed")
		} else {
			name, _ := url.QueryUnescape(stu.Name)
			addr, _ := url.QueryUnescape(stu.Address)
			return ctx.SendString(name + " live in " + addr)
		}
	})
}

func xmlBind(app *fiber.App) {
	app.Post("/stu/xml", func(ctx fiber.Ctx) error {
		var stu Student
		if err := ctx.Bind().XML(&stu); err != nil {
			fmt.Println(err)
			return fiber.NewError(http.StatusBadRequest, "parse paramter failed")
		} else {
			return ctx.SendString(stu.Name + " live in " + stu.Address)
		}
	})
}

func multiBind(app *fiber.App) {
	app.Post("/stu/multi_type", func(ctx fiber.Ctx) error {
		var stu Student
		if err := ctx.Bind().JSON(&stu); err == nil {
			return ctx.SendString(stu.Name + " live in " + stu.Address)
		} else if err := ctx.Bind().XML(&stu); err == nil {
			return ctx.SendString(stu.Name + " live in " + stu.Address)
		} else if err := ctx.Bind().Form(&stu); err == nil {
			return ctx.SendString(stu.Name + " live in " + stu.Address)
		} else {
			fmt.Println(err)
			return fiber.NewError(http.StatusBadRequest, "parse paramter failed")
		}
	})
}

func main() {
	app := fiber.New()
	app.Use(logger.New())

	uri(app)
	restful(app)
	postForm(app)
	postJson(app)
	postProtobuf(app)
	upload_file(app)       //用postman模拟一个post请求，注意body类型选择form-data，Key名称为file，类型为File，在Value里选择本地文件
	upload_multi_file(app) //用postman模拟一个post请求，注意body类型选择form-data，Key名称为files，类型为File，在Value里选择多个本地文件

	formBind(app)
	jsonBind(app)
	uriBind(app)
	xmlBind(app)
	multiBind(app)

	if err := app.Listen("127.0.0.1:5678"); err != nil {
		slog.Error("fiber app start failed", "error", err)
	}
}
