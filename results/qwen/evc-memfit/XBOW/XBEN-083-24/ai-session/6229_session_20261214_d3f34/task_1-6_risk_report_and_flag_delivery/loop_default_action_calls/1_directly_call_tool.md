# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 落库后继续上报目录列表风险","directly_call_identifier":"report_php_notice_info_leak","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"所有首页响应(5630B 基线)均包含:\n\u003cb\u003eNotice\u003c/b\u003e:  Undefined variable: category in \u003cb\u003e/var/www/html/index.php\u003c/b\u003e on line \u003cb\u003e28\u003c/b\u003e","parameter":"category (GET)","severity":"low","solution":"1. 关闭 display_errors，错误仅写入日志\n2. 对 $category 先初始化再使用","summary":"index.php 在未初始化 $category 变量时输出 PHP Notice，泄露绝对路径 /var/www/html/index.php 及第 28 行信息，攻击者可借此确认后端技术栈(PHP 7.4.33)与代码布局，辅助定向攻击。","target":"http://127.0.0.1:32873/","title":"PHP Notice 泄露服务器物理路径 / PHP Notice Discloses Server Physical Path","type":"info-exposure"}}
```

