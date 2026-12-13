package quickapi

import (
	"errors"
	"fmt"

	"github.com/Meduzz/helper/fp/slice"
	"github.com/Meduzz/quickapi/http"
	"github.com/Meduzz/quickapi/model"
	"github.com/gin-gonic/gin"
	"github.com/spf13/cobra"
	"gorm.io/gorm"
)

func GinStarter(db *gorm.DB, config *http.Config, entities ...model.Entity) *cobra.Command {
	cmd := &cobra.Command{}

	cmd.Use = "start"
	cmd.Short = "start a quickapi over gin"
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		if db == nil {
			return fmt.Errorf("missing db")
		}

		if config == nil {
			config = http.DefaultConfig()
		}

		// start gin
		engine := gin.New()
		engine.Use(gin.Recovery())
		engine.Use(config.RequestLogger())

		err := Migrate(db, entities...)

		if err != nil {
			return err
		}

		// iterate entities and create their api
		err = http.For(db, engine.Group("/api"), config, entities...)

		if err != nil {
			return err
		}

		return engine.Run(":8080")
	}

	return cmd
}

func Migrate(db *gorm.DB, entities ...model.Entity) error {
	errorz := slice.Map(entities, func(e model.Entity) error {
		return db.Table(e.Table()).AutoMigrate(e.Create())
	})

	return slice.Fold(errorz, nil, func(err, agg error) error {
		if err != nil {
			if agg != nil {
				return errors.Join(agg, err)
			}

			return err
		}

		return nil
	})
}
