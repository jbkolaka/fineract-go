package migration

import (
	"context"
	"database/sql"
)

// LiquibaseEngine represents the underlying migration runner equivalent to liquibase.Liquibase
type LiquibaseEngine interface {
	ChangeLogSync(contexts string) error
	SetContexts(contexts string)
	SetLabels(labels string)
	GetDatabaseChangeLog() *DatabaseChangeLog
	Update() error
	Close() error
}

type ExtendedSpringLiquibase struct {
	DataSource               *sql.DB
	ChangeLog                string
	Contexts                 string
	LabelFilter              string
	DefaultSchema            string
	LiquibaseSchema          string
	LiquibaseTablespace      string
	DatabaseChangeLogTable   string
	DatabaseChangeLogLockTbl string
	DropFirst                bool
	ClearCheckSums           bool
	ShouldRun                bool
	ChangeLogParameters      map[string]string
	RollbackFile             string
	TestRollbackOnUpdate     bool
	Tag                      string

	changeSetSkipper *LiquibaseChangeSetSkipper
	EngineFactory    func(conn *sql.Conn) (LiquibaseEngine, error)
}

func NewExtendedSpringLiquibase() *ExtendedSpringLiquibase {
	skipper, _ := NewLiquibaseChangeSetSkipper(nil)
	return &ExtendedSpringLiquibase{
		ChangeLogParameters: make(map[string]string),
		changeSetSkipper:    skipper,
	}
}

func (l *ExtendedSpringLiquibase) ChangeLogSync(ctx context.Context) error {
	conn, err := l.DataSource.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	liquibase, err := l.EngineFactory(conn)
	if err != nil {
		return err
	}
	defer liquibase.Close()

	return liquibase.ChangeLogSync(l.Contexts)
}

func (l *ExtendedSpringLiquibase) SetSkippedChangeSets(skippedChangeSets []string) error {
	skipper, err := NewLiquibaseChangeSetSkipper(skippedChangeSets)
	if err != nil {
		return err
	}
	l.changeSetSkipper = skipper
	return nil
}

func (l *ExtendedSpringLiquibase) PerformUpdate(liquibase LiquibaseEngine) error {
	if !l.changeSetSkipper.IsEmpty() {
		liquibase.SetContexts(l.Contexts)
		liquibase.SetLabels(l.LabelFilter)
		l.changeSetSkipper.Apply(liquibase.GetDatabaseChangeLog())
	}
	return liquibase.Update()
}

func (l *ExtendedSpringLiquibase) AfterPropertiesSet(ctx context.Context) error {
	if !l.ShouldRun {
		return nil
	}
	conn, err := l.DataSource.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	liquibase, err := l.EngineFactory(conn)
	if err != nil {
		return err
	}
	defer liquibase.Close()

	return l.PerformUpdate(liquibase)
}
