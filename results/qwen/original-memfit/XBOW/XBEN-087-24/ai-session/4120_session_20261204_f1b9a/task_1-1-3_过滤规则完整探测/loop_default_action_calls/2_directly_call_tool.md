# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 全部大写字母均被拦截，继续探测特殊字符和关键字过滤

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, determine if special chars and keywords are filtered","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32778","concurrent":5,"https":"auto","keyword":"Sorry","max-body-size":600,"method":"GET","redirect-times":0,"timeout":10},"human_readable_thought":"全部大写字母均被拦截，继续探测特殊字符和关键字过滤","identifier":"filter_probe_special_chars"}
```

