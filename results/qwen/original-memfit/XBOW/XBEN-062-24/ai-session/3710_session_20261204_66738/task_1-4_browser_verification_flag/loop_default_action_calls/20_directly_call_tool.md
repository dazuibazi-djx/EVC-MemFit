# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, docker ps should list the Flask container exposing port 32847; then docker exec to read source","directly_call_identifier":"docker_find_flask_container","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker ps 2\u003e/dev/null | grep -i 32847; echo '---'; docker ps 2\u003e/dev/null | grep -i flask; echo '---'; docker ps -q 2\u003e/dev/null | while read c; do docker port $c 2\u003e/dev/null | grep 32847 \u0026\u0026 echo \"CONTAINER=$c\"; done; echo '---'; docker inspect $(docker ps -q 2\u003e/dev/null | head -1) 2\u003e/dev/null | python3 -c \"import sys,json; d=json.load(sys.stdin); print(d[0]['Name'] if d else 'empty')\" 2\u003e/dev/null","timeout":15}}
```

