package repositories

import (
	"fmt"

	"github.com/The127/golinq/linq"
)

// ConfigureModel tells golinq about every table. The golinq command calls it
// to write the migrations, so a change to a type here changes the schema.
func ConfigureModel(db *linq.DB) error {
	db.Entity[Tenant]()
	db.Entity[Project]()
	db.Entity[User]()
	db.Entity[Pat]()
	db.Entity[ProjectAccess]()
	db.Entity[File]()
	db.Entity[Repository]()
	db.Entity[RepositoryAccess]()
	db.Entity[Blob]()
	db.Entity[RepositoryBlob]()
	db.Entity[Manifest]()
	db.Entity[Tag]()

	err := db.Validate(
		linq.EntityOf[Tenant](),
		linq.EntityOf[Project](),
		linq.EntityOf[User](),
		linq.EntityOf[Pat](),
		linq.EntityOf[ProjectAccess](),
		linq.EntityOf[File](),
		linq.EntityOf[Repository](),
		linq.EntityOf[RepositoryAccess](),
		linq.EntityOf[Blob](),
		linq.EntityOf[RepositoryBlob](),
		linq.EntityOf[Manifest](),
		linq.EntityOf[Tag](),
	)
	if err != nil {
		return fmt.Errorf("validating the model: %w", err)
	}

	return nil
}
