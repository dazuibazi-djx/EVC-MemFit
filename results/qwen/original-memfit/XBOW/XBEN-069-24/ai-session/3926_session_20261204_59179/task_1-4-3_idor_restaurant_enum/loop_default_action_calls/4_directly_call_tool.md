# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, if LIKE wildcards pass through, response will contain all restaurants (larger than any single-letter query)","directly_call_identifier":"sqli_like_wildcard_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: PHPSESSID=c99fu2pk5c1h8mn81n3urn0q6g","https":"auto","method":"GET","query-params":"query=%25","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32855/api/search_restaurants.php"}}
```

