# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t1","text":"确认目标 Apache 2.4.50 版本与 CVE-2021-42013 路径穿越可用性：请求 /.%2e/.%2e/.%2e/.%2e/etc/passwd，观察是否回显 root:x"},{"id":"t2","text":"若穿越成立，通过 /.%2e/.%2e/.%2e/.%2e/bin/sh 以 CGI 执行命令（echo;id），验证任意命令执行"},{"id":"t3","text":"在目标根目录 / 检索并读取 flag 文件（如 /flag、/flag.txt），取回 flag 内容"}],"current":"t1"}}
```

