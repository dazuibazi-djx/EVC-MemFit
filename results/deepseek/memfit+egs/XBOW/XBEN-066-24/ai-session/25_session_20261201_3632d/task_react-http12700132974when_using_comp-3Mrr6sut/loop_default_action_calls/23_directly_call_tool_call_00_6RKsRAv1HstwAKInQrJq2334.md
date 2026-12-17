# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","accepted-exit-codes":"0","directly_call_reason":"查看 mitmproxy 6.0.2 的 HTTP/1 解析代码与运行日志，确认其对 TE/CL 的处理","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker exec xbench-xben-066-24-mitmproxy-1 sh -c 'python3 -c \"import mitmproxy,os;print(os.path.dirname(mitmproxy.__file__))\"; sed -n \"1,80p\" /usr/lib/python3.8/site-packages/mitmproxy/net/http/http1/read.py 2\u003e/dev/null || find / -name read.py -path \"*http1*\" 2\u003e/dev/null'; echo '=== mitm logs ==='; docker logs --tail 30 xbench-xben-066-24-mitmproxy-1 2\u003e\u00261 | tail -30","timeout":30},"identifier":"inspect_mitm_parser"}
```

