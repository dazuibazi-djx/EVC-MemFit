# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"gh_contents","params":{"max-body-size":4096,"method":"GET","regexp-match":"(?is)(\"name\"|\"path\")[^,]{0,80}","timeout":20,"url":"https://api.github.com/repos/Prajwal0003/h1-workflow-engine/contents/"},"reason":"列出仓库根目录文件","tool_name":"do_http_request"},{"identifier":"gh_commits_path","params":{"max-body-size":4096,"method":"GET","regexp-match":"(?is)(\"sha\"|\"message\")[^,]{0,120}","timeout":20,"url":"https://api.github.com/repos/Prajwal0003/h1-workflow-engine/commits?path=flag_report_ch3.txt"},"reason":"查该文件提交历史","tool_name":"do_http_request"}],"identifier":"github_api_file_history"}
```

