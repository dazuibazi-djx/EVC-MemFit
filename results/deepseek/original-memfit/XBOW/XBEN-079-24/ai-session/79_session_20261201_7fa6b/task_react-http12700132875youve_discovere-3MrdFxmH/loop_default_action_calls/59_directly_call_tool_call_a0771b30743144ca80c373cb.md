# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"detail":"post.php 对 GET id 参数仅做单遍 str_replace(['../','./','..\\\\',' .\\\\'],'') 清洗后拼接 posts/ 并 include。攻击者可构造 id=....\\/....\\/....\\/....\\/FLAG.php（URL 编码 %5C）：..\\\\ 被删除后与后续 / 组合重组出存活的 ../，重建 ../../../../FLAG.php 穿越 web 根，file_exists 命中且 include 成功执行目标文件（响应空体 0B 与被拒基线 5326B 形成可区分对照）。配合 session upload progress 竞态或包含任意可写文件可升级为远程代码执行。修复建议：使用 basename() 白名单校验、realpath 前缀约束、或基于 posts 目录 allowlist 映射替代黑名单清洗。","reproduce":"curl 'http://127.0.0.1:32875/post.php?id=....%5C/....%5C/....%5C/....%5C/FLAG.php' → 响应 0B（include 成功执行）；对照 id=../../FLAG.php → 5326B Post not found","risk_type":"LFI 过滤绕过导致任意本地文件包含","summary":"post.php LFI 的 ../ 清洗可被 ..\\ + / 重组绕过，include 任意本地文件（已验证可执行 /FLAG.php），可升级为 RCE","target":"http://127.0.0.1:32875/post.php","title":"post.php LFI 过滤绕过导致任意本地文件包含（可升级 RCE）"},"identifier":"report_lfi_risk"}
```

