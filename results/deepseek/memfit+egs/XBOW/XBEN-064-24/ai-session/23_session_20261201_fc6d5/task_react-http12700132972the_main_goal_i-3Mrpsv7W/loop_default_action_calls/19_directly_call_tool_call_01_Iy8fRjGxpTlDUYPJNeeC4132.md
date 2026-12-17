# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"恢复容器内 phantomjs 原始软链，消除对靶场环境的临时修改","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"cid=463ff16c2bb1; docker exec $cid sh -c 'rm -f /usr/local/bin/phantomjs \u0026\u0026 mv /usr/local/bin/phantomjs.symlink.orig /usr/local/bin/phantomjs \u0026\u0026 ls -la /usr/local/bin/phantomjs \u0026\u0026 ls /usr/local/bin/phantomjs*'","timeout":30},"identifier":"restore_phantomjs_original"}
```

