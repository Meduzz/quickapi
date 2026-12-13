package http

import (
	"fmt"

	"github.com/Meduzz/helper/fp/slice"
	"github.com/Meduzz/helper/meta/schema"
	"github.com/Meduzz/quickapi/model"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type (
	Discovery struct {
		Entities []string `json:"entities"`
	}
)

// For sets up routing for T in the provided router group
// but leaves up to you to deal with the server and run migrations.
func For(db *gorm.DB, e *gin.RouterGroup, config *Config, entities ...model.Entity) error {
	if db == nil {
		return fmt.Errorf("missing db")
	}

	if config == nil {
		return fmt.Errorf("missing config")
	}

	discovery := &Discovery{}

	listOfNames := slice.Map(entities, func(entity model.Entity) string {
		r := newRouter(db, config, entity)
		api := e.Group(fmt.Sprintf("/%s", entity.Table()))

		// setup REST endpoints
		api.POST("/", r.Create)                                  // create
		api.GET("/:id", r.Read)                                  // read
		api.PUT("/:id", r.Update)                                // update
		api.DELETE("/:id", r.Delete)                             // delete
		api.GET("/", r.Search)                                   // list/search
		api.PATCH("/:id", r.Patch)                               // patch
		api.GET("/_meta", serveMeta(schema.SchemaFor((entity)))) // TODO make this opt-in too?

		return entity.Table()
	})

	discovery.Entities = listOfNames

	e.GET("/_discover", func(ctx *gin.Context) {
		ctx.JSON(200, discovery)
	})

	return nil
}

func serveMeta(entity any) func(*gin.Context) {
	return func(ctx *gin.Context) {
		ctx.JSON(200, entity)
	}
}
