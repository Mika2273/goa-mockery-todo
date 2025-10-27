package design

import (
	. "goa.design/goa/v3/dsl"
)

var _ = API("todo", func() {
	Title("Todo API")
	Server("todo", func() {
		Host("localhost", func() {
			URI("http://localhost:8080")
		})
	})
})

var TodoPayload = Type("TodoPayload", func() {
	Attribute("title", String, "title", func() {
		MinLength(1)
		MaxLength(100)
	})
	Required("title")
})

var Todo = ResultType("application/vnd.todo+json", func() {
	TypeName("Todo")
	Attributes(func() {
		Attribute("id", String)
		Attribute("title", String)
		Attribute("done", Boolean)
		Required("id", "title", "done")
	})
	View("default", func() {
		Attribute("id")
		Attribute("title")
		Attribute("done")
	})
})

var _ = Service("todos", func() {
	Description("Manage todos")
	Method("list", func() {
		Result(CollectionOf(Todo))
		HTTP(func() {
			GET("/todos")
			Response(StatusOK)
		})
	})

	Method("get", func() {
		Payload(func() {
			Field(1, "id", String)
			Required("id")
		})
		Result(Todo)
		Error("not_found")
		HTTP(func() {
			GET("/todos/{id}")
			Response(StatusOK)
			Response("not_found", StatusNotFound)
		})
	})

	Method("create", func() {
		Payload(TodoPayload)
		Result(func() {
			Attribute("id", String)
			Required("id")
		})
		HTTP(func() {
			POST("/todos")
			Response(StatusCreated)
		})
	})

	Method("rename", func() {
		Payload(func() {
			Field(1, "id", String)
			Field(2, "title", String)
			Required("id", "title")
		})
		HTTP(func() {
			PATCH("/todos/{id}")
			Body("title")
			Response(StatusNoContent)
		})
	})

	Method("complete", func() {
		Payload(func() {
			Field(1, "id", String)
			Required("id")
		})
		HTTP(func() {
			POST("/todos/{id}/complete")
			Response(StatusNoContent)
		})
	})

	Method("delete", func() {
		Payload(func() {
			Field(1, "id", String)
			Required("id")
		})
		HTTP(func() {
			DELETE("/todos/{id}")
			Response(StatusNoContent)
		})
	})
})
