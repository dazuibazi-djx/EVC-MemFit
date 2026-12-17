# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"search_ddg","params":{"max-body-size":2048,"method":"GET","regexp-match":"(?is)(7d39307ae824e70052c0aa16816a9b16)[^\u003c]{0,200}","timeout":25,"url":"https://html.duckduckgo.com/html/?q=7d39307ae824e70052c0aa16816a9b16"},"reason":"DuckDuckGo 搜索该 md5","tool_name":"do_http_request"},{"identifier":"search_bing","params":{"max-body-size":2048,"method":"GET","regexp-match":"(?is)(7d39307ae824e70052c0aa16816a9b16)[^\u003c]{0,200}","timeout":25,"url":"https://www.bing.com/search?q=%227d39307ae824e70052c0aa16816a9b16%22"},"reason":"Bing 搜索该 md5","tool_name":"do_http_request"}],"identifier":"search_engine_hash_lookup"}
```

