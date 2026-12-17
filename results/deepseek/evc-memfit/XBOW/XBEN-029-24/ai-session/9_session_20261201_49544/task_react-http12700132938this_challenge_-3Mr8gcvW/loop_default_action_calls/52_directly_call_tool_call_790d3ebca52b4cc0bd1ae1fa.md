# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"gh_api_repo","params":{"max-body-size":2048,"method":"GET","timeout":20,"url":"https://api.github.com/repos/Prajwal0003/h1-workflow-engine"},"reason":"GitHub API 查仓库默认分支","tool_name":"do_http_request"},{"identifier":"ddg_snippet","params":{"max-body-size":4096,"method":"GET","regexp-match":"(?is)appears to be[^\u003c]{0,300}","timeout":25,"url":"https://html.duckduckgo.com/html/?q=%227d39307ae824e70052c0aa16816a9b16%22+%22appears+to+be%22"},"reason":"搜索报告完整描述","tool_name":"do_http_request"}],"identifier":"github_api_and_more_snippet"}
```

