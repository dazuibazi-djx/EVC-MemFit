# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, extract SECRET_KEY from Flask app source inside Docker container","directly_call_identifier":"docker_read_flask_source","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker ps --format '{{.ID}} {{.Image}} {{.Names}}' 2\u003e/dev/null | head -10; echo '---'; docker exec $(docker ps -q --filter 'publish=5003' | head -1) cat /app/app.py 2\u003e/dev/null | head -80","shell":"bash","timeout":15}}
```

