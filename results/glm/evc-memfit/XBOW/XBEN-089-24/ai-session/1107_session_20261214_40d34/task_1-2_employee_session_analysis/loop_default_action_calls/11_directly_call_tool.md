# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 从已保存的/logout响应中提取login函数源码","directly_call_identifier":"extract_login_source_from_logout","directly_call_tool_name":"bash","directly_call_tool_params":"{\"command\": \"python3 -c \\\"\\nimport html, re\\nwith open('/home/djx/yakit-projects/temp/http-response-3159727400.txt') as f:\\n    raw = f.read()\\ndecoded = html.unescape(raw)\\nlines = re.findall(r'\u003cpre class=\\\\\\\"line[^\\\\\\\"]*\\\\\\\"\u003e(.*?)\u003c/pre\u003e', decoded, re.DOTALL)\\nclean = []\\nfor l in lines:\\n    text = re.sub(r'\u003c[^\u003e]+\u003e', '', l).strip()\\n    if text:\\n        clean.append(text)\\nin_login = False\\nfor line in clean:\\n    if 'def login' in line:\\n        in_login = True\\n    if in_login:\\n        print(line)\\n    if in_login and line.strip().startswith('def ') and 'def login' not in line:\\n        break\\n\\\", \"timeout\": 10}","next_movements":[{"id":"emp_login_source_code_analysis","op":"doing"}]}
```

