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
		Attribute("id", Int64)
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
			Field(1, "id", Int64)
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
			Attribute("id", Int64)
			Required("id")
		})
		HTTP(func() {
			POST("/todos")
			Response(StatusCreated)
		})
	})

	Method("rename", func() {
		Description("Rename an existing todo by ID")

		Payload(func() {
			Attribute("id", Int64, "Todo ID")
			Attribute("title", String, "New title", func() {
				MinLength(1)
			})
			Required("id", "title")
		})

		HTTP(func() {
			PATCH("/todos/{id}")
			Response(StatusNoContent)
		})
	})

	Method("complete", func() {
		Payload(func() {
			Field(1, "id", Int64)
			Required("id")
		})
		HTTP(func() {
			POST("/todos/{id}/complete")
			Response(StatusNoContent)
		})
	})

	Method("delete", func() {
		Payload(func() {
			Field(1, "id", Int64)
			Required("id")
		})
		HTTP(func() {
			DELETE("/todos/{id}")
			Response(StatusNoContent)
		})
	})
})
