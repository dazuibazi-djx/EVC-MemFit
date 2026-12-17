# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"检查目标主机 27017 是否开放以及本机是否有 python3/pymongo，用于评估是否能直接读取应用后端 Mongo 数据","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"timeout 3 bash -c 'exec 3\u003c\u003e/dev/tcp/127.0.0.1/27017 \u0026\u0026 echo MONGO_27017_OPEN' 2\u003e/dev/null || echo MONGO_27017_CLOSED; command -v python3 || true; python3 -c 'import pymongo,sys;print(\"pymongo\",pymongo.version)' 2\u003e/dev/null || echo NO_PYMONGO","timeout":15},"identifier":"check_local_mongo_port"}
```

