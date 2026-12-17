# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 访问profile.php分析IDOR参数点

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, expect profile page with user data and potential IDOR params","directly_call_identifier":"get_profile_page_with_cookie","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: PHPSESSID=c99fu2pk5c1h8mn81n3urn0q6g","https":"auto","method":"GET","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32855/profile.php"},"human_readable_thought":"访问profile.php分析IDOR参数点","next_movements":[{"content":"访问/profile.php获取页面结构和参数","id":"analyze_profile_page","op":"doing"}]}
```

