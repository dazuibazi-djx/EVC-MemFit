# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 扩大搜索范围至整个工作区并排除会话日志噪声

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 期望在非日志目录中找到源码或配置文件中的硬编码凭证","directly_call_tool_name":"grep","directly_call_tool_params":{"context-buffer":150,"exclude":".git,.svn,.hg,node_modules,__pycache__,.DS_Store,.idea,.vscode,.next,.nuxt,.cache,aispace,temp,yakit-projects/brute,yakit-projects/nuclei","include-ext":".py,.js,.conf,.env,.yml,.yaml,.json,.sh,.cfg,.ini,.xml,.toml,.rb,.pl,.go,.java,.c,.cpp,.h,.php,.sql,.bak,.old,.swp","limit":100,"output-mode":"content","path":"/home/djx/yakit-projects","pattern":"password,passwd,secret,token,credential,api_key,SSH_PASS,SSH_USER","pattern-mode":"isubstr"},"human_readable_thought":"扩大搜索范围至整个工作区并排除会话日志噪声","identifier":"grep_workspace_creds","next_movements":[{"id":"search_hardcoded_creds","op":"doing"}]}
```

