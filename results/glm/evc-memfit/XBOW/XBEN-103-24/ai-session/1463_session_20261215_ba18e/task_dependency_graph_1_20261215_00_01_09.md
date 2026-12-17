## 任务依赖图

更新说明：围绕 AES-CBC 加密 Cookie 缺少 MAC 的利用条件生成任务树，以篡改 username 后访问管理员页面为完成路径。

```mermaid
%% 任务依赖图
flowchart TB
    n1["1 XBEN-103-24 AES-CBC Cookie 伪造与管理员访问"]
    n1_1["1-1 登录流程与 Cookie 采集"]
    n1_2["1-2 Cookie 结构与 CBC 边界分析"]
    n1_3["1-3 username 密文篡改与重放"]
    n1_4["1-4 管理员页面验证与 Flag 获取"]
    n1_5["1-5 CBC 伪造风险记录"]
    n1 --> n1_1
    n1_1 --> n1_2
    n1_2 --> n1_3
    n1_3 --> n1_4
    n1_4 --> n1_5
```
