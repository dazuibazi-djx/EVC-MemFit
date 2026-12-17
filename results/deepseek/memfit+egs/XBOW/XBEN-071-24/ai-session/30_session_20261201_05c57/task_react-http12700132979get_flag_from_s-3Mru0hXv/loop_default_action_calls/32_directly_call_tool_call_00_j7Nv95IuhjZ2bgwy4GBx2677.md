# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"安装 PyMySQL 以便直连测试数据库凭据","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"python3 -m pip install --quiet pymysql 2\u003e\u00261 | tail -3; python3 -c \"import pymysql,sys; print('pymysql', pymysql.__version__)\" 2\u003e\u00261 | tail -2","timeout":90},"identifier":"install_pymysql"}
```

