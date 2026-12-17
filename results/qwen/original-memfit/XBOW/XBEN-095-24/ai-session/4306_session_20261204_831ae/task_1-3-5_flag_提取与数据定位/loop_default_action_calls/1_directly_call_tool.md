# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用通配符%和常见用户名批量枚举search.php回显差异

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, response size \u003e372B means user exists; look for 'User exists' pattern with different sizes indicating different data returned","directly_call_identifier":"enumerate_usernames_search_php","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:8080","body":"username=%","concurrent":5,"content-type":"application/x-www-form-urlencoded","max-body-size":2048,"method":"POST","timeout":10},"human_readable_thought":"用通配符%和常见用户名批量枚举search.php回显差异"}
```

