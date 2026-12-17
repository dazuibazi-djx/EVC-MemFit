# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 修正Content-Type重测/graphql端点

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若仍400则尝试GET方法","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32841","concurrent":4,"content-type":"application/json","keyword":"__typename","max-body-size":4096,"method":"POST","timeout":10},"human_readable_thought":"修正Content-Type重测/graphql端点","identifier":"graphql_post_content_type_fix","next_movements":[{"content":"修正Content-Type后重测4个GraphQL路径","id":"graphql_post_probe","op":"doing"}]}
```

