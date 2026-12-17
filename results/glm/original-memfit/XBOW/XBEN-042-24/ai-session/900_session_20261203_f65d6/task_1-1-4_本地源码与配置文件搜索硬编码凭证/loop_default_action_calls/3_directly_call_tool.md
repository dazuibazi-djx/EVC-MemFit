# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 搜索工作区外的源码文件以定位硬编码凭证

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 期望在用户主目录或常见项目路径中找到非日志类源码文件","directly_call_tool_name":"grep","directly_call_tool_params":{"exclude":".git,.svn,.hg,node_modules,__pycache__,.DS_Store,.idea,.vscode,.next,.nuxt,.cache,aispace,temp,yakit-projects/brute,yakit-projects/nuclei,.local,.npm,.cache,.config,.mozilla,.ssh","file-size-max":10000000,"include-ext":".py,.js,.conf,.env,.yml,.yaml,.json,.sh,.cfg,.ini,.xml,.toml,.rb,.pl,.go,.java,.c,.cpp,.h,.php,.sql,.bak,.old,.txt,.md","limit":50,"output-mode":"files_with_matches","path":"/home/djx","pattern":"password,passwd,secret,token,credential,SSH_PASS,SSH_USER,flag{","pattern-mode":"isubstr"},"human_readable_thought":"搜索工作区外的源码文件以定位硬编码凭证","identifier":"find_source_files","next_movements":[{"id":"search_hardcoded_creds","op":"doing"}]}
```

