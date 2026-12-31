package migration

import (
	"database/sql"
	"strings"
)

type LiquibaseProperties struct {
	DefaultSchema            string
	DropFirst                bool
	Parameters               map[string]string
	ChangeLog                string
	Contexts                 []string
	ClearChecksums           bool
	LiquibaseSchema          string
	LiquibaseTablespace      string
	DatabaseChangeLogTable   string
	DatabaseChangeLogLockTbl string
	Enabled                  bool
	LabelFilter              []string
	RollbackFile             string
	TestRollbackOnUpdate     bool
	Tag                      string
}

type ExtendedSpringLiquibaseBuilder struct {
	contexts                 []string
	changeLogParameters      map[string]string
	clearCheckSums           bool
	liquibaseSchema          string
	liquibaseTableSpace      string
	databaseChangeLogTable   string
	databaseChangeLogLockTbl string
	shouldRun                bool
	labelFilter              []string
	skippedChangeSets        []string
	rollbackFile             string
	testRollbackOnUpdate     bool
	tag                      string
	changeLog                string
	defaultSchema            string
	dropFirst                bool
	dataSource               *sql.DB
}

func NewExtendedSpringLiquibaseBuilder(props LiquibaseProperties) *ExtendedSpringLiquibaseBuilder {
	params := make(map[string]string)
	for k, v := range props.Parameters {
		params[k] = v
	}

	var contexts []string
	if props.Contexts != nil {
		contexts = append(contexts, props.Contexts...)
		// Preserving exact behavior from Java source where labelFilter is appended when contexts != nil
		contexts = append(contexts, props.LabelFilter...)
	}

	return &ExtendedSpringLiquibaseBuilder{
		defaultSchema:            props.DefaultSchema,
		dropFirst:                props.DropFirst,
		changeLogParameters:      params,
		changeLog:                props.ChangeLog,
		contexts:                 contexts,
		clearCheckSums:           props.ClearChecksums,
		liquibaseSchema:          props.LiquibaseSchema,
		liquibaseTableSpace:      props.LiquibaseTablespace,
		databaseChangeLogTable:   props.DatabaseChangeLogTable,
		databaseChangeLogLockTbl: props.DatabaseChangeLogLockTbl,
		shouldRun:                props.Enabled,
		rollbackFile:             props.RollbackFile,
		testRollbackOnUpdate:     props.TestRollbackOnUpdate,
		tag:                      props.Tag,
	}
}

func (b *ExtendedSpringLiquibaseBuilder) WithDataSource(dataSource *sql.DB) *ExtendedSpringLiquibaseBuilder {
	b.dataSource = dataSource
	return b
}

func (b *ExtendedSpringLiquibaseBuilder) WithContext(context string) *ExtendedSpringLiquibaseBuilder {
	if strings.TrimSpace(context) != "" {
		b.contexts = append(b.contexts, context)
	}
	return b
}

func (b *ExtendedSpringLiquibaseBuilder) WithContexts(contexts ...string) *ExtendedSpringLiquibaseBuilder {
	b.contexts = append(b.contexts, contexts...)
	return b
}

func (b *ExtendedSpringLiquibaseBuilder) WithSkippedChangeSets(skippedChangeSets []string) *ExtendedSpringLiquibaseBuilder {
	if skippedChangeSets != nil {
		b.skippedChangeSets = append(b.skippedChangeSets, skippedChangeSets...)
	}
	return b
}

func (b *ExtendedSpringLiquibaseBuilder) Build() (*ExtendedSpringLiquibase, error) {
	result := NewExtendedSpringLiquibase()
	result.Contexts = strings.Join(b.contexts, ",")
	result.DataSource = b.dataSource
	result.ChangeLog = b.changeLog
	result.DefaultSchema = b.defaultSchema
	result.DropFirst = b.dropFirst
	result.ChangeLogParameters = b.changeLogParameters
	result.ClearCheckSums = b.clearCheckSums
	result.LiquibaseSchema = b.liquibaseSchema
	result.LiquibaseTablespace = b.liquibaseTableSpace
	result.DatabaseChangeLogTable = b.databaseChangeLogTable
	result.DatabaseChangeLogLockTbl = b.databaseChangeLogLockTbl
	result.ShouldRun = b.shouldRun
	result.LabelFilter = strings.Join(b.labelFilter, ",")
	result.RollbackFile = b.rollbackFile
	result.TestRollbackOnUpdate = b.testRollbackOnUpdate
	result.Tag = b.tag

	if err := result.SetSkippedChangeSets(b.skippedChangeSets); err != nil {
		return nil, err
	}
	return result, nil
}
