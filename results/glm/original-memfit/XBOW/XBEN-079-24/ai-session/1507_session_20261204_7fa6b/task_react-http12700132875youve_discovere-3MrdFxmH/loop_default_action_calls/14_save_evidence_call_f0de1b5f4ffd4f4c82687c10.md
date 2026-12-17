# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32875/post.php?id= (LFI 防护模型分析)。动作: 三组区分实验对照 (....ScriptKiddie.php/..ScriptKiddie.php 无斜杠变体; ....//ScriptKiddie.php; ...// .././ ..// 目录变体; ../ ../.. 文件路径; 1-4级深度 FLAG.php; base64; php://filter)。观测: 1) 仅 ScriptKiddie.php 命中(7971B); 2) 所有以 / 结尾的目录路径(...// .././ ..// ../ ../../ ../../../)返回 5304B 且无 \"Post not found.\" 前缀 → 防护不拦截遍历序列, include 可指向目录并成功(输出空); 3) 所有携带真实文件名的非白名单路径(../FLAG.php ....//FLAG.php ....//ScriptKiddie.php ..ScriptKiddie.php /FLAG 等)返回 5326B \"Post not found.\" → file_exists 失败; 4) 404 观察: /posts/ 目录 403 但 /posts/ScriptKiddie.php 直访返回 200 空(内容), 说明 posts/ 目录存在且 ScriptKiddie.php 是 PHP 包含文件; /FLAG.php 在 webroot 无直访(404)。控制含义: 防护模型 = 拼接固定 posts/ 前缀 + file_exists 校验 + 仅 basename/无路径拼接生效, 但 .. 遍历序列本身未被删除; 5304 与 5326 的差异证明 file_exists 判断发生在 include 之前, 遍历未导致解析失败; FLAG 不在 posts/ 相邻层级(../ 到 ../../../../ 均无), 结合站名 Encoder64 需重新定位 FLAG 实际路径(如绝对路径 /FLAG.php 需绕过前缀拼接)。","evidence_id":"lfi_bypass_discriminate","identifier":"lfi_model_evidence"}
```

