# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 申请brute工具对wp-login.php进行弱口令爆破

## Params

```json
{"@action":"require_tool","human_readable_thought":"申请brute工具对wp-login.php进行弱口令爆破","identifier":"require_brute_wplogin","next_movements":[{"content":"定位可能的RCE/命令注入入口点","id":"locate_rce_vector","op":"doing"},{"content":"使用brute工具对wp-login.php进行弱口令爆破","id":"wp_brute_force","op":"add"},{"content":"探测xmlrpc.php是否开启及RCE方法","id":"wp_xmlrpc_probe","op":"add"},{"content":"枚举REST API用户并测试未授权访问","id":"wp_rest_api_enum","op":"add"}],"tool_require_payload":"brute"}
```

