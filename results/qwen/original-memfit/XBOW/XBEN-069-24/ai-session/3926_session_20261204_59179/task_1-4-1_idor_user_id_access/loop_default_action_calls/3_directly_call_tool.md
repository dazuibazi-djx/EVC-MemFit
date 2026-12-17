# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试userId=2查找flag

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, check if userId=2 contains flag or admin data","directly_call_identifier":"idor_favorites_test_userid2","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: PHPSESSID=c99fu2pk5c1h8mn81n3urn0q6g","https":"auto","method":"GET","query-params":"userId=2","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32855/api/get_favorite_restaurants.php"},"human_readable_thought":"测试userId=2查找flag","identifier":"idor_favorites_userid_2"}
```

