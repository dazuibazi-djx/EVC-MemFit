# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"grep -o 'No results\\|Search Results\\|not found\\|searching for[^\u003c]*\\|query[^\u003c]\\{0,80\\}' '/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-728314296.txt' | head -20; echo ---; grep -n 'container' '/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-728314296.txt' | head -5"}}
```

