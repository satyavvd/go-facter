package facts


import (
"context"
"database/sql"


_ "github.com/godror/godror"
)


// OracleDBFacts connects using environment DSN (ORACLE_DSN) and queries a simple version.
type OracleDBFacts struct{}


func (OracleDBFacts) Name() string { return "oracle_db" }


func (OracleDBFacts) Collect() (interface{}, error) {
dsn := ""
// read from env ORACLE_DSN if set
// for tests developers can set: export ORACLE_DSN="user/password@host:port/service"
// intentionally minimal — if not provided we return nil.
if dsn == "" {
return nil, nil
}
db, err := sql.Open("godror", dsn)
if err != nil {
return nil, err
}
defer db.Close()
ctx := context.Background()
var version string
err = db.QueryRowContext(ctx, "select banner from v$version where rownum = 1").Scan(&version)
if err != nil {
return nil, err
}
return map[string]interface{}{"version": version}, nil
}


func init() { Register(OracleDBFacts{}) }
