# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## PHP 报错泄露源码路径\n主体: POST /sku_search.php\n动作: 发送 search[]=test (数组类型参数)\n观测: 响应返回 Warning: Array to string conversion in /var/www/html/sku_search.php on line 10，确认 Web 根目录为 /var/www/html/，且第 10 行存在字符串转换操作\n控制含义: 已获取绝对路径与代码行号信息；当前任务 trigger_php_error 目标达成；下一步应基于此路径尝试 LFI 或继续 Twig 沙箱绕过测试","identifier":"php_error_path_leak","next_movements":[{"id":"trigger_php_error","op":"done"},{"id":"vuln_exploit","op":"doing"}]}
```

