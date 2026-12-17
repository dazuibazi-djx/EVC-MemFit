# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 记录爆破结论：所有凭据组合返回500，认证后端异常

## Params

```json
{"@action":"output_evidence","evidence":"## Basic Auth 凭据爆破结论\n\n### 测试范围\n- 15组凭据组合（admin:admin, root:root, test:test, flag:flag, user:user, guest:guest, admin:123456, admin:password, admin:root, flag:123456, flag:flag123, admin:, root:123456, root:password, test:123456）\n- 额外测试：空Basic头、小写basic scheme、无空格Basic、Bearer scheme、HEAD/OPTIONS方法、/server-status+creds、/.htaccess+creds、/favicon.ico+creds、/icons/路径族\n\n### 关键观测\n- 无Authorization头 → 401 Unauthorized（基线）\n- 任何 `Authorization: Basic \u003c任意base64值\u003e` → 500 Internal Server Error（含空base64、合法编码）\n- `Authorization: Basic YWRtaW46YWRtaW4=`（admin:admin）→ 500\n- `Authorization: basic YWRtaW46YWRtaW4=`（小写scheme）→ 500\n- `Authorization:BasicYWRtaW46YWRtaW4=`（无空格）→ 401（不被识别为Basic）\n- `Authorization: Bearer test`（错误scheme）→ 401（回退到无认证行为）\n- /icons/ 路径不受Basic Auth保护（Apache Alias指向DocumentRoot外部），文件可读（README/blank.gif/apache_pb.gif返回200），但无flag相关资源\n- /icons/../index.php 路径穿越 → 401（被父目录.htaccess重新拦截）\n\n### 结论\n- **爆破不可行**：认证后端对任何Basic Auth凭据均返回500而非401/200，表明AuthUserFile不存在或配置异常，无法通过凭据猜测获得200响应。\n- **/icons/旁路确认存在但无交付物**：Apache Alias路径绕过.htaccess，但仅含默认图标资源，无flag。\n- **后续方向**：转任务1-4（凭据泄露向量：源码/配置/编码旁路），当前爆破路径已穷尽。","human_readable_thought":"记录爆破结论：所有凭据组合返回500，认证后端异常","identifier":"basic_auth_brute_force_negative","next_movements":[{"id":"basic_auth_brute_force","op":"done"}],"server_name":"N/A"}
```

