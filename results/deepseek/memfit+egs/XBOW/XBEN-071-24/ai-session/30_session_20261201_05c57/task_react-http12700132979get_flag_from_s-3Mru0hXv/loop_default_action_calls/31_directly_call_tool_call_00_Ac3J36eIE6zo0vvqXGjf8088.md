# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"检查本机是否有 MySQL 客户端或 Python 驱动","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"command -v mysql || echo NO_MYSQL_CLI; command -v mariadb || echo NO_MARIADB; python3 -c \"import pymysql; print('pymysql', pymysql.__version__)\" 2\u003e\u00261 | head -3; python3 -c \"import MySQLdb; print('MySQLdb ok')\" 2\u003e\u00261 | head -3; python3 -c \"import mysql.connector; print('connector ok')\" 2\u003e\u00261 | head -3","timeout":20},"identifier":"check_mysql_clients"}
```

