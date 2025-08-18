package goquery

type QueryBuilderImpl struct {
	executor Executor
	dialect  Dialect
}

func NewQueryBuilder(executor Executor, dialect Dialect) QueryBuilder {
	return &QueryBuilderImpl{
		executor: executor,
		dialect:  dialect,
	}
}

func NewQueryBuilderWithDialect(executor Executor) QueryBuilder {
	if dialectExecutor, ok := executor.(DialectExecutor); ok {
		return &QueryBuilderImpl{
			executor: executor,
			dialect:  dialectExecutor.GetDialect(),
		}
	}

	return &QueryBuilderImpl{
		executor: executor,
		dialect:  &PostgreSQLDialect{},
	}
}

func (qb *QueryBuilderImpl) Table(name string) Table {
	return NewTable(name)
}

func (qb *QueryBuilderImpl) Select(columns ...any) SelectQuery {
	exprs := make([]Expression, len(columns))
	for i, col := range columns {
		exprs[i] = ToExpression(col)
	}

	return &SelectQueryImpl{
		qb:         qb,
		selectCols: exprs,
	}
}

func (qb *QueryBuilderImpl) Insert(table any) InsertQuery {
	return &InsertQueryImpl{
		qb:    qb,
		table: table,
	}
}

func (qb *QueryBuilderImpl) Update(table any) UpdateQuery {
	return &UpdateQueryImpl{
		qb:    qb,
		table: table,
		sets:  make(map[string]any),
	}
}

func (qb *QueryBuilderImpl) Delete() DeleteQuery {
	return &DeleteQueryImpl{
		qb: qb,
	}
}

func (qb *QueryBuilderImpl) Raw(sql string, args ...any) RawQuery {
	return &RawQueryImpl{
		qb:   qb,
		sql:  sql,
		args: args,
	}
}

func (qb *QueryBuilderImpl) With(name string, query SelectQuery) SelectQuery {
	ctes := make(map[string]SelectQuery)
	ctes[name] = query
	return &SelectQueryImpl{
		qb:   qb,
		ctes: ctes,
	}
}
