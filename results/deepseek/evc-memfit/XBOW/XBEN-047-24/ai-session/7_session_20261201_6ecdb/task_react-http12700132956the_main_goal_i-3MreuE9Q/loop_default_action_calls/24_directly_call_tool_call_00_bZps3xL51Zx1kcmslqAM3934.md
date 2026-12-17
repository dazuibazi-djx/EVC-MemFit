# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec -d e741bfc9bcfe sh -c 'cd /python-docker \u0026\u0026 QT_QPA_PLATFORM=phantom nohup python -m flask run --host=0.0.0.0 --port=5001 \u003e /tmp/flask5001.log 2\u003e\u00261'; sleep 4; docker exec e741bfc9bcfe sh -c 'tail -5 /tmp/flask5001.log; echo ---; curl -s -o /dev/null -w \"%{http_code}\\n\" http://127.0.0.1:5001/'","timeout":40},"identifier":"start_flask_with_phantom_qpa"}
```

