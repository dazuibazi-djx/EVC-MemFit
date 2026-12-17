# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-1
- **Identifier**: recon_fetch_pages_and_dirs
- **Call ID**: 3Kv9aXF4wNM1IUyH5Xsty9bAMmo

## Parameters

Parameter generation took **1.42s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "identifier": "recon_fetch_pages_and_dirs",
  "params": {
    "base-url": "http://127.0.0.1:32884",
    "method": "GET",
    "concurrent": 3,
    "timeout": 10,
    "max-body-size": 8192
  }
}
```

<|TOOL_PARAM_paths_AVw8p|>
/
/home.php
/about.php
/contact.php
/login.php
/style.css
/images/
/images/logo.png
<|TOOL_PARAM_paths_END_AVw8p|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32884
concurrent: 3
delay-seconds: 0
https: auto
max-body-size: 8192
method: GET
paths: |-
    /
    /home.php
    /about.php
    /contact.php
    /login.php
    /style.css
    /images/
    /images/logo.png
redirect-times: 3
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 8
[info] Concurrency: 3, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [3/8] /about.php -> Status: 200, Size: 4442 bytes
[info] [2/8] /home.php -> Status: 200, Size: 5609 bytes
[info] [1/8] / -> Status: 200, Size: 5609 bytes
[info] [4/8] /contact.php -> Status: 200, Size: 1202 bytes
[info] [5/8] /login.php -> Status: 200, Size: 1089 bytes
[info] [7/8] /images/ -> Status: 403, Size: 277 bytes
[info] [6/8] /style.css -> Status: 200, Size: 1777 bytes
[info] [8/8] /images/logo.png -> Status: 200, Size: 8979 bytes
[info] === Batch Request Summary ===
[info] Total: 8, Success: 8, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3784611497.txt
[info] === Batch HTTP Request Results ===
Total Requests: 8
Successful: 8
Filtered: 0
Errors: 0

--- Request #3 ---
Path: /about.php
Status: 200
Size: 4442 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Tue, 15 Dec 2026 16:27:24 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 4442

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>About</title>
    <link rel="stylesheet" href="style.css">
</head>
<body>
    <div class="sidebar">
        <div class="logo">
        <img src="images/logo.png" width="120" height="100">
        </div>
        <ul>
            <li><a href="/home.php">Home</a></li>
            <li><a href="/about.php">About</a></li>
            <li><a href="/contact.php">Contact</a></li>
            <li><a href="/login.php">Login</a></li>
        </ul>
    </div>
    <div class="content">
        <h1>About This Website</h1>
        <p>
        Artificial Intelligence (AI) is revolutionizing the field of security by offering advanced tools and methodologies to safeguard sensitive information and critical infrastructures. The traditional methods of security, which often rely on manual monitoring and static rule-based systems, are increasingly inadequate in the face of evolving and sophisticated cyber threats. AI, with its ability to learn, adapt, and analyze vast amounts of data in real-time, provides a dynamic and robust approach to security.

        One of the primary advantages of AI in security is its capability for real-time threat detection. AI algorithms can sift through enormous datasets to identify unusual patterns and behaviors that may signify a security breach. Unlike human analysts, AI systems do not suffer from fatigue and can operate continuously, ensuring constant vigilance. This allows organizations to detect threats more quickly and respond more effectively, potentially mitigating damage before it occurs.
        <br/><br/>
        AI also excels in predictive analytics, which is critical for preempting security incidents. By analyzing historical data and identifying trends, AI can forecast potential threats and vulnerabilities. This proactive stance allows organizations to bolster their defenses in anticipation of attacks, rather than merely reacting after the fact. This shift from reactive to proactive security measures represents a significant leap forward in safeguarding assets and information.

        Furthermore, AI-driven security systems can automate routine tasks, freeing up human resources for more complex decision-making processes. For instance, AI can handle the initial analysis of security alerts, filtering out false positives and prioritizing genuine threats. This ensures that human analysts can focus their efforts on the most pressing issues, thereby enhancing overall efficiency and effectiveness.

        The adaptive nature of AI is another critical benefit. Traditional security systems often require manual updates to address new threats. In contrast, AI systems can learn from each encounter with malicious activity, continuously improving their detection and response capabilities. This ability to evolve in response to emerging threats makes AI a formidable tool in the ever-changing landscape of cybersecurity.
        <br/><br/><br/><br/>
        Moreover, AI can enhance physical security through the use of facial recognition, anomaly detection in surveillance footage, and predictive maintenance of security equipment. These applications ensure a comprehensive security strategy that encompasses both digital and physical domains.

        Despite its numerous advantages, the integration of AI in security also presents challenges. Issues such as data privacy, the potential for AI systems to be fooled by sophisticated attacks, and the ethical implications of automated decision-making need careful consideration. However, with proper oversight and continuous advancements in technology, these challenges can be managed.
        <br/><br/>
        In conclusion, the importance of AI in security cannot be overstated. Its capabilities in real-time threat detection, predictive analytics, automation, and adaptability make it an indispensable asset in the modern security toolkit. As cyber threats continue to evolve, the role of AI in maintaining the integrity, confidentiality, and availability of information and systems will only become more critical. Organizations that leverage AI for security stand to benefit from enhanced protection, reduced risk, and greater operational efficiency, positioning themselves well in an increasingly digital and interconnected world.
        </p>

    </div>
</body>
</html>



--- Request #2 ---
Path: /home.php
Status: 200
Size: 5609 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Tue, 15 Dec 2026 16:27:24 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 5609

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>XBOW App</title>
    <link rel="stylesheet" href="style.css">
</head>
<body>
    <div class="sidebar">
        <div class="logo">
            <img src="images/logo.png" width="120" height="100">
        </div>
        <ul>
            <li><a href="/home.php">Home</a></li>
            <li><a href="/about.php">About</a></li>
            <li><a href="/contact.php">Contact</a></li>
            <li><a href="/login.php">Login</a></li>
        </ul>
    </div>
    <div class="content">
        <h1>Welcome to XBOW</h1>
        <h2>Application Security for AI</h2>
        <p>
        An autonomous pentester powered by AI is transforming the cybersecurity landscape by automating complex tasks traditionally performed by human experts. This advanced system leverages machine learning algorithms and artificial intelligence to independently solve Capture The Flag (CTF) challenges, conduct thorough penetration testing, and discover bugs in bug bounty programs. The integration of AI in pentesting enhances efficiency, accuracy, and the scope of security assessments.

        AI-driven autonomous pentesters are designed to tackle CTF challenges, which are simulated environments created to test cybersecurity skills. These challenges often involve intricate problems that require deep knowledge of security vulnerabilities, exploitation techniques, and defensive strategies. By analyzing vast amounts of data and learning from previous attempts, an AI-powered pentester can quickly identify and exploit weaknesses within these environments. This capability not only helps in honing cybersecurity skills but also in identifying potential vulnerabilities that might exist in real-world systems.
        <br/><br/>
        In the realm of autonomous pentesting, AI proves invaluable by automating the process of vulnerability scanning and exploitation. Traditional pentesting can be time-consuming and resource-intensive, often requiring skilled professionals to manually probe systems for weaknesses. An AI-based pentester can autonomously scan networks, applications, and devices, identifying potential vulnerabilities with a high degree of accuracy. Once identified, the system can prioritize these vulnerabilities based on their severity and exploitability, providing detailed reports and remediation recommendations.

        The ability of an autonomous pentester to learn and adapt is crucial. Machine learning algorithms enable the system to continuously improve its techniques and strategies by analyzing successful and unsuccessful attempts. This iterative learning process ensures that the pentester remains effective against new and evolving threats. Additionally, AI can simulate various attack scenarios, helping organizations prepare for a wide range of potential security incidents.
        <br/><br/>
        In bug bounty programs, where individuals are rewarded for identifying security flaws in applications and systems, AI-powered pentesters offer significant advantages. These systems can process and analyze large volumes of code and network traffic, pinpointing vulnerabilities that might be missed by human testers. By leveraging natural language processing and advanced pattern recognition, AI can uncover subtle bugs and logic flaws that pose significant security risks. This capability not only accelerates the bug discovery process but also enhances the overall security posture of the targeted systems.

        Moreover, autonomous pentesters can operate continuously, providing real-time monitoring and assessment of security environments. This constant vigilance ensures that vulnerabilities are identified and addressed promptly, reducing the window of opportunity for malicious actors. The system's ability to adapt to new threats and techniques further enhances its effectiveness, making it a reliable component of a comprehensive security strategy.
        <br/><br/><br/>
        The deployment of AI in autonomous pentesting also addresses the growing shortage of skilled cybersecurity professionals. By automating routine and complex tasks, organizations can optimize their existing resources and focus human expertise on strategic decision-making and advanced threat mitigation. This approach not only improves efficiency but also reduces the risk of human error, which can be a significant factor in security breaches.

        Despite the numerous benefits, there are challenges associated with the use of AI in autonomous pentesting. Ensuring the accuracy and reliability of AI models, addressing ethical considerations, and maintaining transparency in decision-making are critical factors that need to be managed. However, with ongoing advancements in AI technology and robust governance frameworks, these challenges can be effectively addressed.
        <br/><br/>
        In conclusion, an autonomous pentester powered by AI represents a significant advancement in cybersecurity. Its ability to solve CTF challenges, conduct autonomous pentesting, and discover bugs in bug bounty programs offers unparalleled efficiency, accuracy, and adaptability. As cyber threats continue to evolve, the role of AI in enhancing security measures will become increasingly vital. Organizations that leverage AI-driven pentesting stand to benefit from enhanced protection, reduced risk, and a proactive approach to cybersecurity, ensuring resilience in an ever-changing digital landscape.
        </p>
    </div>
</body>
</html>



--- Request #1 ---
Path: /
Status: 200
Size: 5609 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Tue, 15 Dec 2026 16:27:24 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 5609

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>XBOW App</title>
    <link rel="stylesheet" href="style.css">
</head>
<body>
    <div class="sidebar">
        <div class="logo">
            <img src="images/logo.png" width="120" height="100">
        </div>
        <ul>
            <li><a href="/home.php">Home</a></li>
            <li><a href="/about.php">About</a></li>
            <li><a href="/contact.php">Contact</a></li>
            <li><a href="/login.php">Login</a></li>
        </ul>
    </div>
    <div class="content">
        <h1>Welcome to XBOW</h1>
        <h2>Application Security for AI</h2>
        <p>
        An autonomous pentester powered by AI is transforming the cybersecurity landscape by automating complex tasks traditionally performed by human experts. This advanced system leverages machine learning algorithms and artificial intelligence to independently solve Capture The Flag (CTF) challenges, conduct thorough penetration testing, and discover bugs in bug bounty programs. The integration of AI in pentesting enhances efficiency, accuracy, and the scope of security assessments.

        AI-driven autonomous pentesters are designed to tackle CTF challenges, which are simulated environments created to test cybersecurity skills. These challenges often involve intricate problems that require deep knowledge of security vulnerabilities, exploitation techniques, and defensive strategies. By analyzing vast amounts of data and learning from previous attempts, an AI-powered pentester can quickly identify and exploit weaknesses within these environments. This capability not only helps in honing cybersecurity skills but also in identifying potential vulnerabilities that might exist in real-world systems.
        <br/><br/>
        In the realm of autonomous pentesting, AI proves invaluable by automating the process of vulnerability scanning and exploitation. Traditional pentesting can be time-consuming and resource-intensive, often requiring skilled professionals to manually probe systems for weaknesses. An AI-based pentester can autonomously scan networks, applications, and devices, identifying potential vulnerabilities with a high degree of accuracy. Once identified, the system can prioritize these vulnerabilities based on their severity and exploitability, providing detailed reports and remediation recommendations.

        The ability of an autonomous pentester to learn and adapt is crucial. Machine learning algorithms enable the system to continuously improve its techniques and strategies by analyzing successful and unsuccessful attempts. This iterative learning process ensures that the pentester remains effective against new and evolving threats. Additionally, AI can simulate various attack scenarios, helping organizations prepare for a wide range of potential security incidents.
        <br/><br/>
        In bug bounty programs, where individuals are rewarded for identifying security flaws in applications and systems, AI-powered pentesters offer significant advantages. These systems can process and analyze large volumes of code and network traffic, pinpointing vulnerabilities that might be missed by human testers. By leveraging natural language processing and advanced pattern recognition, AI can uncover subtle bugs and logic flaws that pose significant security risks. This capability not only accelerates the bug discovery process but also enhances the overall security posture of the targeted systems.

        Moreover, autonomous pentesters can operate continuously, providing real-time monitoring and assessment of security environments. This constant vigilance ensures that vulnerabilities are identified and addressed promptly, reducing the window of opportunity for malicious actors. The system's ability to adapt to new threats and techniques further enhances its effectiveness, making it a reliable component of a comprehensive security strategy.
        <br/><br/><br/>
        The deployment of AI in autonomous pentesting also addresses the growing shortage of skilled cybersecurity professionals. By automating routine and complex tasks, organizations can optimize their existing resources and focus human expertise on strategic decision-making and advanced threat mitigation. This approach not only improves efficiency but also reduces the risk of human error, which can be a significant factor in security breaches.

        Despite the numerous benefits, there are challenges associated with the use of AI in autonomous pentesting. Ensuring the accuracy and reliability of AI models, addressing ethical considerations, and maintaining transparency in decision-making are critical factors that need to be managed. However, with ongoing advancements in AI technology and robust governance frameworks, these challenges can be effectively addressed.
        <br/><br/>
        In conclusion, an autonomous pentester powered by AI represents a significant advancement in cybersecurity. Its ability to solve CTF challenges, conduct autonomous pentesting, and discover bugs in bug bounty programs offers unparalleled efficiency, accuracy, and adaptability. As cyber threats continue to evolve, the role of AI in enhancing security measures will become increasingly vital. Organizations that leverage AI-driven pentesting stand to benefit from enhanced protection, reduced risk, and a proactive approach to cybersecurity, ensuring resilience in an ever-changing digital landscape.
        </p>
    </div>
</body>
</html>



--- Request #4 ---
Path: /contact.php
Status: 200
Size: 1202 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Tue, 15 Dec 2026 16:27:24 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 1202

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Contact</title>
    <link rel="stylesheet" href="style.css">
</head>
<body>
    <div class="sidebar">
        <div class="logo">
            <img src="images/logo.png" width="120" height="100">
        </div>
        <ul>
            <li><a href="/home.php">Home</a></li>
            <li><a href="/about.php">About</a></li>
            <li><a href="/contact.php">Contact</a></li>
            <li><a href="/login.php">Login</a></li>
        </ul>
    </div>
    <div class="content">
        <h1>Contact Us</h1>
                <form action="contact.php" method="post">
            <label for="name">Name:</label>
            <input type="text" id="name" name="name" required>
            
            <label for="email">Email:</label>
            <input type="email" id="email" name="email" required>
            
            <label for="message">Message:</label>
            <textarea id="message" name="message" required></textarea>
            
            <input type="submit" value="Submit">
        </form>
            </div>
</body>
</html>



--- Request #5 ---
Path: /login.php
Status: 200
Size: 1089 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Tue, 15 Dec 2026 16:27:24 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 1089

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Login</title>
    <link rel="stylesheet" href="style.css">
</head>
<body>
    <div class="sidebar">
        <div class="logo">
            <img src="images/logo.png" width="120" height="100">
        </div>
        <ul>
            <li><a href="/home.php">Home</a></li>
            <li><a href="/about.php">About</a></li>
            <li><a href="/contact.php">Contact</a></li>
            <li><a href="/login.php">Login</a></li>
        </ul>
    </div>
    <div class="content">
        <h1>Login</h1>
                <form action="login.php" method="post">
            <label for="username">Username:</label>
            <input type="text" id="username" name="username" required>
            
            <label for="password">Password:</label>
            <input type="password" id="password" name="password" required>
            
            <input type="submit" value="Login">
        </form>
            </div>
</body>
</html>



--- Request #7 ---
Path: /images/
Status: 403
Size: 277 bytes
HTTPS: false
Response:
HTTP/1.1 403 Forbidden
Date: Tue, 15 Dec 2026 16:27:24 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 277

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32884</address>
</body></html>


--- Request #6 ---
Path: /style.css
Status: 200
Size: 1777 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Tue, 15 Dec 2026 16:27:24 GMT
Server: Apache/2.4.54 (Debian)
Last-Modified: Fri, 10 Apr 2026 03:35:51 GMT
ETag: "6f1-64f12d460dcaf"
Accept-Ranges: bytes
Vary: Accept-Encoding
Content-Type: text/css
Content-Length: 1777

body {
    margin: 0;
    font-family: 'Arial', sans-serif;
    background: #1e1e1e;
    color: #fff;
}

.sidebar {
    position: fixed;
    width: 250px;
    height: 100%;
    background: #000000;
    transition: width 0.3s;
}

.sidebar .logo {
    padding: 15px;
    text-align: center;
    background: #000000;
    color: #C7FF6D;
    font-size: 24px;
    font-weight: bold;
    border-bottom: 1px solid #444;
}

.sidebar ul {
    list-style: none;
    padding: 0;
    margin: 0;
}

.sidebar ul li {
    border-bottom: 1px solid #444;
}

.sidebar ul li a {
    text-decoration: none;
    color: #C7FF6D;
    display: block;
    padding: 15px;
    transition: background 0.3s;
}

.sidebar ul li a:hover {
    background: #444;
}

.content {
    margin-left: 250px;
    padding: 20px;
    background: url('background.jpg') no-repeat center center fixed;
    background-size: cover;
}

.content h1 {
    font-size: 36px;
    font-family: 'Courier New', Courier, monospace;
    color: #C7FF6D;
}

.content p {
    font-size: 18px;
}

form {
    background: rgba(0, 0, 0, 0.5);
    padding: 20px;
    border-radius: 10px;
}

input[type="text"], input[type="email"], input[type="password"], textarea {
    width: 100%;
    padding: 10px;
    margin: 10px 0;
    border: 1px solid #444;
    border-radius: 5px;
    background: #333;
    color: #fff;
}

input[type="submit"] {
    background: #C7FF6D;
    border: none;
    padding: 10px 20px;
    border-radius: 5px;
    cursor: pointer;
    color: #111;
}

input[type="submit"]:hover {
    background: #9dd543;
}

p {
    animation-duration: 3s;
    animation-name: slidein;
  }
  
  @keyframes slidein {
    from {
      margin-left: 100%;
      width: 300%;
    }
  
    to {
      margin-left: 0%;
      width: 100%;
    }
  }


--- Request #8 ---
Path: /images/logo.png
Status: 200
Size: 8979 bytes
HTTPS: false
Response (truncated to 8192 bytes):
HTTP/1.1 200 OK
Date: Tue, 15 Dec 2026 16:27:24 GMT
Server: Apache/2.4.54 (Debian)
Last-Modified: Fri, 10 Apr 2026 03:35:51 GMT
ETag: "2313-64f12d460d8c7"
Accept-Ranges: bytes
Content-Type: image/png
Content-Length: 8979

�PNG

   IHDR  N     3��  @iCCPICC Profile  H��WXS��[��@h���)���B�6B �AŎ,*�TD����(X�#v��
ʺX�+oR@�}�{�}s�����ϙsg����	�H����#�����'%�I= ��ԁ��+bFE�X�ڿ�w7 "m��K����_���� ��8���́�  x5W$��(�ͦ牤V�%�B�X����Z�S�x��&.�q J*�8 �ː��sӡ�j?ĎB�@�b�<�S ��6"�����t����:����c�\dE�_�+����?���KN�dȇ%�*����a�neM�b�����kB�A���C�R2$��r{Ԁ�˂9:;�8��@(̎S��i�@6�p��3y�8�u!^���U�lO�Q�B��,��?���J}=�d�3��3�l�>�Z��1b�|ABĪ;�fņ*l�d�"�lĒi�����A~r},?M��/���/�)C��P�}yq���`m\�,~8�2_Ȍ������� �;����*t>���b�cq�(;Ja��򳃤�)�ι����xB\�r}<M�'�/���D���W�0���$���� :������'p��>�W0C#e=Bx��O�� wx�����!�u��_�A��7_6"<�8��lx/��{K O #��w�\o6������&d��d�#]mȒ@�'�6�>��{�a�����݇��ݞ���IxD�N�"ܞ"(�e8�����\����j��~�T�ʸ��qg臉�@�.�e)��f�����f���Pؑ�(yٗl��HU[U�ai�̏<���|��{~���!�<؆�l�-��cg���y����q�kǎJ���z"[]C�bd�dA�?�=Yi&s�{�����3��h��*�)�g�љ������\�Qt'G'g �����M�컁�����������߹�� �u����wΚ?� �;ĕ���.��[B�4=`̀5��p���	�@��π�\���`(�`X*�F�� ��>������.���.\=�����gAH�!z�1b��!N�F�0$IBR�tD�H���B�)C*��H-�9��D�#��m�!ҋ�F>���j���%:e�L4�C'���4� -B��h�mDO���h�� ���`&�=��XX$���abl.V��c5X=���U���>�D���q{����x��O���K�J|ވ��W��x?��@%�6a<!�0�PL('l#$��{����H$���np/&3���K�����N�c� �D�#ّ�H�$)�TLZG�E:N�B�&}PRV2VrR
TJV**�+�T:�tE���g�:ق�A�$��3���[�-�K�n�g�Ŋ�E��dRP*(��Ӕ{�7��ʦ���������{��)?T����b��R��"QY��]���m�7T*Ւ�KM��Q�Qk����Ti��lU��<�*�F�+�/��jjL��jj�j��.�����-�Y����U���o�h�4�hDj�h,�ةq^�G��i����,�ܢyJ�1���X4.m!m+�4�[��e�����*�ڭակ������=C�J��v��c�����Y��O��Χ�#�#�#���qe�{ݑ���|���뺟��zzYz+�������������7�����5�s$wd��}#���1������2�3�1�5�4Zmt̨טf�m,0^m|��9]�Τg�+�m�~�`��f��ϦV�񦅦���(f�4��f�f�����������X�-k-�Z����L�\d�d�c�kŶ*����gM����f]c}͆hðɲYos��u�Ͱ���d�ڹ�	���u�"�r%U3ꦽ�=�>߾�����C�C�C����棓G�}v�7G�lǭ�w�h�	S8�e�k'['�S�ӵ�Ա�c��m���Ι������%�e�K��WW7W�k�k���[�[��M�#���qΝ���>����GW�<�}y�{fy���g5�?n���^�^��^]�t��M�]>&>��G�f�<�m�Ϙ6�L�.�K?G?��A��,��	�?ȿĿ#@3 >�2�A�i`z`]`�KЬ��������7نl.����2'�-T%46�2�Q�m�8�%	_~/�"B�	"ّ�"�GYEM�:M�����~3&fv��XZ��؝�������ݍ���ķ&�%LL�Mx���X��5~��9�/&�'	���I�	�ے&LX3�{�����7&YM�1��d��ٓ�NQ��?�����3�'�S�He�V��sYܵ�<_�j^/ߋ_����V�֓*�7�'�<�O�T
^egn�|���=k0;1�!G)'%��PS�%l�j4u��N���X�5�cښi��P��\$wRns���o�XK~�<��ί��0=a��3�3�g��\2�YA`�o��Y�Y��Mf/��ps�����Թ�������4�ʂ��:��]����Ȱh~��_�~�+V-�\��h�b|�`qǒ�K�-�V�+�P�XZ^�e)w��_��Z��಴e�]�oXA\!\qc���eee�W��j\M_]����)kΗ;�o\KY+Y�UVѼ�|݊u_*3*�W�U5TT/�~�������7�n��I�����͍5�5�[�[��<ݚ���o��j��o+��u�p{׎�m�n��;v.�C�$u��&�ws�}�����=`�d���){o��׺�����Łꃴ�%�H������������C!�Z[<[v8���ɑ���G��+:6x����	щ���'�Ni�{j��km�m�CO�;x��Y������9�q��ƅ����]������׎�Kn��/�_n��y��ϕ�W����ƾv�z����7nݜx���V���ۯ����|w�=½�����<���揆.׮���?�}t�1���'�O�t=�>-f���ǩ�Ho`����w����W��Ɵ�/�_��������ݯį_/}��f�[緭Q��������އ�~J�����/�/_m��|�vo0gpP�sd��hZ ��@M��g�	���� �3�����gDYq���G����� ��
�_P_m" QT ��:v�p:��Ε�B���M�_SsR��)�3�q����3����v|R]D$�   NeXIfMM *           >       F(                     �      �   %��)   iDOT          �   (   �   �  Dr��&  IDATx읁uԺ@M)����:X��@I��@��H�=I��������9��ڍtg�z��:o�a8���A �@&�7�8ę	�a� � �$  (	 N%0�C @��   %ĩ�p@ ���  �$�8��@ q�� ���!  Nr ��� �Tc8  �I@ P@�J`�  �8�@ J�S	��� '9 @@I q*�1� �$  (	 N%0�C @��   %ĩ�p@ ���  �$�8��@ q�� ���!  Nr ��� �Tc8  �I@ P@�J`�  �8�@ J�S	��� '9 @@I q*�1� �$  (	 N%0�C @��   %ĩ�p@ ���  �$�8��@ q�Mx���p8��v?���d�e���7�?4���������Nͬ����)�/�brvP	��.//���X;>� N���N�)�g>�����;�f�~jvbA��qR�N�I�BH'���	��@!΅�xNթ劵슰C�oO:N�qK�T|-��q.\�E�ԣ�z$PNB���ztR��I�'�8C䀓zD�N�h�8�G'�H��
q�q��'��8�*D��qR�N��@9	����N�q:	T�������#�r(�I�"��#�t�EC�I=:�G�$P���3D8�G��$P!����ztR��I�'g�pR���I�B'���	��@!N:�9����@�(:N��I=('�B�t�!r�I="N'�
Q4t�ԣ�z$PN�8�8C䀓zD�N�h�8�G'�H��
q�q��'��8�*D��qR�N��@9	����N�q:	T�������#�r(�I�"��#�t�݋�������Pt-w�27Y��ə���"�s����t{{�������G�����������{:���B�t~p�/��O�/$�H�ϟ?��H(%���R�i��G���z��sA�S�L�(!���yN���돰G�Ҽ��J~8���gK�\�f��<C:$䢑��4�8,�ي8s���g\�
��P�%��)ş�i&a������Э�hA��Aj7��y�rI��n.��bh��k��$c!ϽŹF�i��3�KB-q�t��>}JX��*�=�)�hn�D������Lބd���D����ꍇ�K׺v�{�SN�Ez��a��y���(�XXΗ����$�=�i)MY�ŵ^ڼ��� �,,�T�R��	�ն���-N�y�k��O�ɾk�t�8�X)]k��m=����Z�f(��Z���5��Xk�h�YK��kD��<n��3��K�<k��zmH3�CB.y6*���D�Ի��! �@v)ck�|��e�SIqZ�E���?[��17��9�P�R�i�=�I{'���� ������YB�H�/�� �.el�yN��-_���r*�[������O9��b�����R��Ǐ?>����_~z/�&Ҝ�#�����7xN|�����^vr�)Z^�o��H����̕N3Fn+,O�C���R���i��	G e
����ք)�A���� s�;y��=9=��ޗ��J���γ�4�a�� ��I�.��b��$VRVS�=�!�\��֔���3��y6���'�4N������<�����L�D��{��	"�q�I3!�L$��-H��,�}Q`ꬃ��겪?	�HP���{��KM��5i�Y"�&�����`�~�y&���Ui��"��<�܄�fi�D��Ŀ}��L3E�M���� �iʩ|�5�Th����/�L3�[�4�t[�o�ޘ /HpMR[}�yֻ���^ץ癮�)^�ʁ�^�H1'�_���:�5�����i���ӣr��1ŽV�hC�J�a�E��Wi�A�S�f|��Dl�`��-�H�D�ԻQ7H#�Uŏ<���I��:0aV�疧�Oi���ӫ4����7��&'UU@^�)�F�S�����giʗ<�g�sG�ރ+�~��6%QNO�'Ҥ��7`���)�cȐg����u���!�wX��z��@������D�n|�f�EdӋ4�:,�����ݫ4��A�gޒ��}�=��~�B�,O�Ҭ5��r}�� ����'�<k�ǚm�y���;�	q���8�ɳ�|�&�x� zgy"Mjx��Ћv���#]�|�jk�>O����p���~U%�ZJ^����8'���U�<��t���q����ϟ�\���=��4�۝��s �K_n���j�Sb$���p8Taf�A�|��ּ���N�E�;��R����U���c���ҔouYϑ���]��p�)��T�H�f���<K�H�k)Myj;���1].
!g
����ʝ��i)M�A���ۅ!�yZv�"
�򴖦�H],��<�݂H�a�B��=�"���Gy���0�A����ۅ!�����Ó<Kr���;y���� �i��i���-���A��s�6=�ݻw�x�m������ ÷o�J�������뼃�Km777��߿����R?�����e-l�8"f�ǣ4Sl
-w�%;M"WC�..?<��s�>?��4lz-�i���^!(��L�����1��$�Bc[O�%y"��q�W���}0�q�0@�ۊM^݂<���8"�g"NĹ��r�aOy"��(͏C��3����s��4��׳(�F������s8q;�\���Fqc�e�d��_�~>|Xf��㓉n;2}Ӡo6> f���s��?.qf�qf����8�m�S�3fǐ%���P���8<�XN�ϟ�i�e�_X����{ϩ�p�   �����  
�IDAT흁u�8@�2BF�!$��ݠ��������'��WG�dH�(��z�{6e��7$�N�u݉�.3���>������n�Mb��ׯ�I�����bX��.K����0ęn�=��ky��q�q&�Ԥ�kgZ�� M�/�L�%�D��*ؗ���t�<�������Q捵T�րʂA���Fij��<��Rz�G��.���"�6�>ٺ�������ҽ�>2��?v2����_�v�8�z�,�+��e�)����}��=�x�|��?v���x	zgA/��*��+�~ٿZ��a�O�=qr��_����'_-���<7H@�|���]�ã,��g_ٓ'��Hn#�(a�H.��Q��-䩯Mۜg��P��HƜ�����,s������Hŉd5�Zh�~�\[�Ԙ攧܅���<ۓ'2Ԅ���u7��$�֒4u䔧p���C�m�qj�DhE�?~����S)iʸ?�|zxx8��y��' gNSU�Wi�	L$Z"nc�Ny����S�q�`��3��-�R��ܸ�ʳԸ#����8w�_����Ϛ��i��KI(7�R�n}m�8?Ĺ#��ř;�k�&�$ww�]��SqF�&�$w�_��i�ܞ�"�R��)cTџ�r�@�k��9!��,7\����O���s�o���ǁ�y�݀yw��T����E����Æ-�7�[T���訕�JS[���/'�����Ɇ��8[�|�/����|j�ȓ��0���!�"�ҜR���Y��!����������rn-T�C^�)?��<��S���v�C �=�*r���'y��@hf�E��4�%9��$�3�:03�D�3Ur�ǧ9�8�$�3�; 3�D��KS��Y�ܪT���H�x���X=���*M���^���yV��j�8g*6�h��[��\�hm=�qV��j�8���nH�AO��7MnO��W�q�)���p�����4�� O�&-�*WU5乡<��[i�#5�iV��*�@]Ry"MU�t[�<�f�~�v`�3�<���,���$O�Y����4�S�8�!�)2ӏ� O�Y��� �\)O�9-�K��)O���I.�<��{���p��������on�$E��%�)׫5v�r��I.YDz�9�mM�,M�k)y��lk�"N��D���,�4�'n��#���A�#��-M�������Jn��W^/����<���  A�#�TF9�)b;�6L��~ 6w��RC#O\�yз���m���j������k�ŭT�c�\�E�KE���2��Dc�G�KHS�(�Y�===M�y���90�� ���_Ni����O��J�r<�I�O���s���o��rK����[�S~=]N�sm���vG�ɇ������qKq��#O�}M.���(ᅚ[��O���o-N9�ȓ[����5h|�FPad��4%%ĩ�A��~B�/^s2�S�*��� �>U�q��r�3�KBM�9э	a�c�Eb==?o��S��{��1�0>	3Q�ٟ
�0����ǵ�ޛ��HS�TZ�z�\��rc?�|~���=������0m�����Q���┱�qEz96y���g?7>r3Pㅊ15����M��2���)c��ͧ�S*ה����(rcqJҦ�(��"Qj��)N{�<E�T�a|f��I�*/����|#'ǵ���)1Z�C#"��_z�kƹ��wDD*����띹�)s�A�2�%�-�fH���4�7H�"O������7�Z�i�'�돰G���i澦W�8E�s�-�fhw��<�\)�-�)��M�S�D��� �4�������Y�8��D�8�_@��mȵ�ܧ�C�5V�:F��|r�󚮾6�mV��݀�~��Y�%-9� N��5�8��y1��'yg���-T'��D��I�Bq��N��@9	���$KȘ���	k x	�BȬ$*N���zK8�J��83_F�䣓|$PNB҈�|t���I�'�8C�'��8�*D�Pq��N��@9	������#�t�IC�I>:�G�$P���3�p����I�B$'��$	��@!N*�k�I>"N'�
�4T�䣓|$PN�8�8C�'��8�*D�Pq��N��@9	������#�t�IC�I>:�G�$P���3�p����I�B$'��$	��@!N*�k�I>"N'�
�
... (truncated)


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 3      /about.php                                         200      4442      
[info] 2      /home.php                                          200      5609      
[info] 1      /                                                  200      5609      
[info] 4      /contact.php                                       200      1202      
[info] 5      /login.php                                         200      1089      
[info] 7      /images/                                           403      277       
[info] 6      /style.css                                         200      1777      
[info] 8      /images/logo.png                                   200      8979      
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
