package dao

import "gorm.io/gorm"

// Dao is the data access object container, holding the DB connection
// and providing access to all sub-DAOs.
type Dao struct {
	db       *gorm.DB
	Entity   EntityDao
	Tag      TagDao
	Category CategoryDao
	Relation RelationDao
}

// New creates a new Dao instance with all sub-DAOs initialized.
func New(db *gorm.DB) *Dao {
	d := &Dao{db: db}
	d.Entity = &entityDao{db: db}
	d.Tag = &tagDao{db: db}
	d.Category = &categoryDao{db: db}
	d.Relation = &relationDao{db: db}
	return d
}

// Transaction executes fn within a database transaction.
// If fn returns an error the transaction is rolled back, otherwise committed.
func (d *Dao) Transaction(fn func(tx *Dao) error) error {
	return d.db.Transaction(func(gormTx *gorm.DB) error {
		txDao := &Dao{db: gormTx}
		txDao.Entity = &entityDao{db: gormTx}
		txDao.Tag = &tagDao{db: gormTx}
		txDao.Category = &categoryDao{db: gormTx}
		txDao.Relation = &relationDao{db: gormTx}
		return fn(txDao)
	})
}
