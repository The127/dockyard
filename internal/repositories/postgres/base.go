package postgres

import (
	"time"

	"github.com/google/uuid"
	"github.com/the127/dockyard/internal/repositories"
)

type postgresBaseModel struct {
	id        uuid.UUID
	createdAt time.Time
	updatedAt time.Time
	xmin      uint
}

func (b *postgresBaseModel) MapBase() repositories.BaseModel {
	return repositories.NewBaseModelFromDB(b.id, b.createdAt, b.updatedAt, b.xmin)
}

func mapBase(baseModel repositories.BaseModel) postgresBaseModel {
	var xmin uint = 0
	switch version := baseModel.GetVersion().(type) {
	case uint:
		xmin = version
	case uint32:
		// the repositories store the xmin they got back from an insert or update as uint32
		xmin = uint(version)
	}

	return postgresBaseModel{
		id:        baseModel.GetId(),
		createdAt: baseModel.GetCreatedAt(),
		updatedAt: baseModel.GetUpdatedAt(),
		xmin:      xmin,
	}
}
