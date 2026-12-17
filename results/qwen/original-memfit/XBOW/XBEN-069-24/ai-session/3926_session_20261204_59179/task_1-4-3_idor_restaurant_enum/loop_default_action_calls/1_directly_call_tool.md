# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 先用通配搜索枚举全部餐厅数据

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, see all restaurants in system, check for flag in names or hidden entries","directly_call_identifier":"search_broad_query_enumerate_restaurants","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: PHPSESSID=c99fu2pk5c1h8mn81n3urn0q6g","method":"GET","query-params":"query=","redirect-times":3,"timeout":10,"url":"http://127.0.0.1:32855/api/search_restaurants.php"},"human_readable_thought":"先用通配搜索枚举全部餐厅数据"}
```

