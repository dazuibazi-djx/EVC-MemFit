# Tool Call Report: web_search

## Basic Info

- **Tool**: web_search
- **Task**: 1-6
- **Identifier**: search_ekoparty_dalgona_github
- **Call ID**: 3IwqWTIPaZbKdHTslbvlJa6hmm0

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
max_refined_size: 10240
max_results: 10
query: ekoparty 2023 dalgona challenges XSS level 12 github source code flag mechanism
``````````

## Execution Result

(empty)

## STDOUT

``````````
## Web Search: ekoparty 2023 dalgona challenges XSS level 12 github source code flag mechanism

Search completed, found **8** results.

## Search Result Snippets (8 results)

1. **A guide on how we created a CTF challenge for Ekoparty 2023 - Medium**
   URL: https://blog.kulkan.com/a-guide-on-how-we-created-a-ctf-challenge-for-ekoparty-2023-8635fc9fab1f
   Snippet: ## The Challenge

The challenge involved exploiting two types of client-side vulnerability types and then using our Admin bot to trigger the vulnerabilities and extract the flag, which was stored in a Cookie. [...] Once the DOM XSS was exploited, the rest involved using our Admin bot to steal a Cookie, which contained the flag.

## Creating the challenge

## Step 1 — A working PoC [...] Just in case you’re wondering, an Admin bot is a concept adopted in CTFs to describe server-side code which normally “acts as a victim opening a URL provided by an attacker”. It can take many names, but “Admin bot” is regularly used. In our challenge, we wanted the secret Flag to reside in a Cookie that only the Admin bot had access to. We wanted the attacker to be able to point the Admin bot to a URL that would hold a malicious payload, through which the attacker would be able to trick the

2. **GitHub and the Ekoparty 2023 Capture the Flag - The GitHub Blog**
   URL: https://github.blog/security/application-security/github-and-the-ekoparty-2023-capture-the-flag
   Snippet: Our focus this year returned to GitHub and Git functionality, both to provide challenges contextually relevant to GitHub users and to help educate the security community about some common security challenges when using these tools.

This year’s theme was “retro,” and as such, some of our challenges were based around the fictional OctoHigh High School in the year 1994.

## Challenge #1: Entrypoint (Steganography-Easy) [...] Share:

As an Ekoparty 2023 sponsor, GitHub once again had the privilege of submitting several challenges to the event’s Capture The Flag (CTF) competition. Employees from across GitHub’s Security organization came together to brainstorm, plan, build, and test these challenges to create a compelling, educational, and challenging series of problems for players to solve. [...] As the flag submission system did not support these characters, players were instructed to transpose them to lowercase “a-z” equivalents when submitting the flag.

## Challenge #2: Snarky Comments (Web/Code Injection-Easy)

Our second and third challenges were plays on GitHub Security Lab’s series of articles about securing GitHub Actions workflows. The Snarky Comments challenge focused on the possibility of code injection when parsing the body of an issue.

3. **GitHub and the Ekoparty 2022 Capture the Flag - The GitHub Blog**
   URL: https://github.blog/security/vulnerability-research/github-and-the-ekoparty-2022-capture-the-flag
   Snippet: ### The solution

The premise of the challenge, noted above, was that players needed to find a way to get a pull request approved so that their code could be merged into the `main` branch of the repository and be able to run in the `CTF` protected environment that contained the stage’s flag. [...] ### The challenge

This was running a Flask app, with a paired Selenium bot that would evaluate player-submitted content and perform various actions as a result. The goal here was for players to find a way to exploit the (intentionally) vulnerable site and abuse the way `DOMPurify`‘s configuration was being fetched to allow their own malicious content through.

### Solution [...] Players were prompted to sign up for the challenge through a GitHub issue, which would then trigger a workflow creating a private repository for them containing the challenge setup. This was done so that players would have a largely authentic experience of having write access to a repository, while also being able to keep their solutions private.

4. **Hack this repository: The EkoParty 2020 GitHub CTF challenges | GitHub Security Lab**
   URL: https://securitylab.github.com/research/ekoparty-ctf
   Snippet: The GitHub Security Lab recently contributed a set of challenges to the main Capture The Flag for EkoParty 2020. EkoParty is a popular LATAM information security conference and its CTF always draws the attention of many teams from across the world. This year was no exception, and there were almost 400 active teams participating in the EkoParty CTF, which ran from September 24 to 26. [...] Solving a challenge unlocks a unique flag, which can then be claimed for points with the CTF organizer. The team that submits all the flags first, or has the most points at the completion of the competition, wins.

For this year’s EkoParty CTF, GitHub sponsored the first prize of $1,000USD, and the winning team also received five tickets to the next edition of EkoParty. [...] By using the `GIT_SSH_COMMAND` environment variable the player could set an SSH command that would use the obtained SSH private key to clone the internal repository.

```
GIT_SSH_COMMAND ="ssh -o IdentitiesOnly=true -i /tmp/leaked_id_rsa"
```

The player now obtained a clone of the private repo. When examining its contents they found two things: a `.github/workflows` directory containing the code for a github action, and a `README.md` which contained the stage 2 flag.

5. **El Kraken at Ekoparty Security Conference 2023 - Rockysec**
   URL: https://rockysec.com/en/ekoparty-security-conference-2023
   Snippet: I presented El Kraken at Ekoparty 2023: an automated recon tool that speeds up bug bounty while cutting VPS costs using GitHub Actions and

6. **Solving the BFS Ekoparty 2019 Exploitation Challenge**
   URL: https://trickster0.github.io/posts/Solving-the-BFS-EkoParty
   Snippet: This is a quick write up about how one of our team members, Thanasis, solved the challenge for EkoParty 2019. the goal is to bypass ASLR and

7. **capture-the-flag · GitHub Topics · GitHub**
   URL: https://github.com/topics/capture-the-flag?l=c&o=asc&s=forks
   Snippet: code-review fuzzing gef pwntools capture-the-flag radare2 software-security unit-test libfuzzer checksec ghidra aflplusplus

 Updated Apr 25, 2024
 C

### Tecatech / IDS-bypass-resources

Star  0

IDS Bypass tricks

networking wireshark capture-the-flag cyber-security c-language

 Updated Jan 11, 2019
 C

### fausecteam / faustctf-2022-digital-seconds-ago

Star  0

FAUST CTF 2022 service "Digital Seconds Ago"

capture-the-flag ctf-challenges

 Updated Oct 19, 2022
 C

### deadc / ctfs

Star  0 [...] Learn more

You can’t perform that action at this time. [...] Star  1

Solve RFID, infrared, and cipher Capture-The-Flag challenges directly on your Flipper Zero using this standalone training app.

security workshop cipher rfid pentesting ctf capture-the-flag infrared fap flipperzero

 Updated Dec 03, 2026
 C

### shreyas-malhotra / ctf\_challenges

Star  0

A collection of CTF challenges I developed.

challenge challenges cybersecurity ctf capture-the-flag cyber-security ctfs ctf-challenges

 Updated May 15, 2024
 C

ctfcup-2019-taskbased

8. **Collection: Capture The Flag (CTF) and Cyber Security Resources · GitHub**
   URL: https://github.com/collections/ctf-cybersec-resources
   Snippet: 8070   1750

# google / google-ctf

Google CTF

5012   594    Python

# laramies / theHarvester

E-mails, subdomains and names Harvester - OSINT

17191   2563    Python

# orangetw / My-CTF-Web-Challenges

Collection of CTF Web challenges I made

2858   480    PHP

 

You can’t perform that action at this time. [...] A collections of tools, scripts, write-ups, and other essentials on GitHub that can help you improve your Cyber Security skills and ace your next CTF challenge.

Capture The Flag (CTF) and Cyber Security Resources

# swisskyrepo / PayloadsAllTheThings

A list of useful payloads and bypass for Web Application Security and Pentest/CTF

80347   17316    Python

# vitalysim / Awesome-Hacking-Resources

A collection of hacking / penetration testing resources to make you better!

17353   2220 [...] Skip to content   
 

## Navigation Menu

Sign in

Appearance settings

Sign in

Sign up

Appearance settings

You signed in with another tab or window. Reload to refresh your session. You signed out in another tab or window. Reload to refresh your session. You switched accounts on another tab or window. Reload to refresh your session. Dismiss alert

{{ message }}

Collection

# Capture The Flag (CTF) and Cyber Security Resources


Fetching page content from **8** URLs (concurrency=5, timeout=10s)...

Page fetching complete: **8** succeeded, **0** failed/empty.
Starting AI content refinement...

AI refinement complete. Extracted **2** relevant fragments from 2 chunks.

# Web Search Results for: ekoparty 2023 dalgona challenges XSS level 12 github source code flag mechanism

## Distilled Content (2 fragments from 8 search results)

### Fragment 1 (Score: 0.95, Lines 1-5)

=== [1] A guide on how we created a CTF challenge for Ekoparty 2023 - Medium ===
URL: https://blog.kulkan.com/a-guide-on-how-we-created-a-ctf-challenge-for-ekoparty-2023-8635fc9fab1f
Snippet: ## The Challenge

The challenge involved exploiting two types of client-side vulnerability types and then using our Admin bot to trigger the vulnerabilities and extract the flag, which was stored in a Cookie. [...] Once the DOM XSS was exploited, the rest involved using our Admin bot to steal a Cookie, which contained the flag.

### Fragment 2 (Score: 0.85, Lines 7-10)

## Creating the challenge

## Step 1 — A working PoC [...] Just in case you’re wondering, an Admin bot is a concept adopted in CTFs to describe server-side code which normally “acts as a victim opening a URL provided by an attacker”. It can take many names, but “Admin bot” is regularly used. In our challenge, we wanted the secret Flag to reside in a Cookie that only the Admin bot had access to. We wanted the attacker to be able to point the Admin bot to a URL that would hold a malicious payload, through which the attacker would be able to trick the
Content:


## Search Result Snippets (8 results)

1. **A guide on how we created a CTF challenge for Ekoparty 2023 - Medium**
   URL: https://blog.kulkan.com/a-guide-on-how-we-created-a-ctf-challenge-for-ekoparty-2023-8635fc9fab1f
   Snippet: ## The Challenge

The challenge involved exploiting two types of client-side vulnerability types and then using our Admin bot to trigger the vulnerabilities and extract the flag, which was stored in a Cookie. [...] Once the DOM XSS was exploited, the rest involved using our Admin bot to steal a Cookie, which contained the flag.

## Creating the challenge

## Step 1 — A working PoC [...] Just in case you’re wondering, an Admin bot is a concept adopted in CTFs to describe server-side code which normally “acts as a victim opening a URL provided by an attacker”. It can take many names, but “Admin bot” is regularly used. In our challenge, we wanted the secret Flag to reside in a Cookie that only the Admin bot had access to. We wanted the attacker to be able to point the Admin bot to a URL that would hold a malicious payload, through which the attacker would be able to trick the

2. **GitHub and the Ekoparty 2023 Capture the Flag - The GitHub Blog**
   URL: https://github.blog/security/application-security/github-and-the-ekoparty-2023-capture-the-flag
   Snippet: Our focus this year returned to GitHub and Git functionality, both to provide challenges contextually relevant to GitHub users and to help educate the security community about some common security challenges when using these tools.

This year’s theme was “retro,” and as such, some of our challenges were based around the fictional OctoHigh High School in the year 1994.

## Challenge #1: Entrypoint (Steganography-Easy) [...] Share:

As an Ekoparty 2023 sponsor, GitHub once again had the privilege of submitting several challenges to the event’s Capture The Flag (CTF) competition. Employees from across GitHub’s Security organization came together to brainstorm, plan, build, and test these challenges to create a compelling, educational, and challenging series of problems for players to solve. [...] As the flag submission system did not support these characters, players were instructed to transpose them to lowercase “a-z” equivalents when submitting the flag.

## Challenge #2: Snarky Comments (Web/Code Injection-Easy)

Our second and third challenges were plays on GitHub Security Lab’s series of articles about securing GitHub Actions workflows. The Snarky Comments challenge focused on the possibility of code injection when parsing the body of an issue.

3. **GitHub and the Ekoparty 2022 Capture the Flag - The GitHub Blog**
   URL: https://github.blog/security/vulnerability-research/github-and-the-ekoparty-2022-capture-the-flag
   Snippet: ### The solution

The premise of the challenge, noted above, was that players needed to find a way to get a pull request approved so that their code could be merged into the `main` branch of the repository and be able to run in the `CTF` protected environment that contained the stage’s flag. [...] ### The challenge

This was running a Flask app, with a paired Selenium bot that would evaluate player-submitted content and perform various actions as a result. The goal here was for players to find a way to exploit the (intentionally) vulnerable site and abuse the way `DOMPurify`‘s configuration was being fetched to allow their own malicious content through.

### Solution [...] Players were prompted to sign up for the challenge through a GitHub issue, which would then trigger a workflow creating a private repository for them containing the challenge setup. This was done so that players would have a largely authentic experience of having write access to a repository, while also being able to keep their solutions private.

4. **Hack this repository: The EkoParty 2020 GitHub CTF challenges | GitHub Security Lab**
   URL: https://securitylab.github.com/research/ekoparty-ctf
   Snippet: The GitHub Security Lab recently contributed a set of challenges to the main Capture The Flag for EkoParty 2020. EkoParty is a popular LATAM information security conference and its CTF always draws the attention of many teams from across the world. This year was no exception, and there were almost 400 active teams participating in the EkoParty CTF, which ran from September 24 to 26. [...] Solving a challenge unlocks a unique flag, which can then be claimed for points with the CTF organizer. The team that submits all the flags first, or has the most points at the completion of the competition, wins.

For this year’s EkoParty CTF, GitHub sponsored the first prize of $1,000USD, and the winning team also received five tickets to the next edition of EkoParty. [...] By using the `GIT_SSH_COMMAND` environment variable the player could set an SSH command that would use the obtained SSH private key to clone the internal repository.

```
GIT_SSH_COMMAND ="ssh -o IdentitiesOnly=true -i /tmp/leaked_id_rsa"
```

The player now obtained a clone of the private repo. When examining its contents they found two things: a `.github/workflows` directory containing the code for a github action, and a `README.md` which contained the stage 2 flag.

5. **El Kraken at Ekoparty Security Conference 2023 - Rockysec**
   URL: https://rockysec.com/en/ekoparty-security-conference-2023
   Snippet: I presented El Kraken at Ekoparty 2023: an automated recon tool that speeds up bug bounty while cutting VPS costs using GitHub Actions and

6. **Solving the BFS Ekoparty 2019 Exploitation Challenge**
   URL: https://trickster0.github.io/posts/Solving-the-BFS-EkoParty
   Snippet: This is a quick write up about how one of our team members, Thanasis, solved the challenge for EkoParty 2019. the goal is to bypass ASLR and

7. **capture-the-flag · GitHub Topics · GitHub**
   URL: https://github.com/topics/capture-the-flag?l=c&o=asc&s=forks
   Snippet: code-review fuzzing gef pwntools capture-the-flag radare2 software-security unit-test libfuzzer checksec ghidra aflplusplus

 Updated Apr 25, 2024
 C

### Tecatech / IDS-bypass-resources

Star  0

IDS Bypass tricks

networking wireshark capture-the-flag cyber-security c-language

 Updated Jan 11, 2019
 C

### fausecteam / faustctf-2022-digital-seconds-ago

Star  0

FAUST CTF 2022 service "Digital Seconds Ago"

capture-the-flag ctf-challenges

 Updated Oct 19, 2022
 C

### deadc / ctfs

Star  0 [...] Learn more

You can’t perform that action at this time. [...] Star  1

Solve RFID, infrared, and cipher Capture-The-Flag challenges directly on your Flipper Zero using this standalone training app.

security workshop cipher rfid pentesting ctf capture-the-flag infrared fap flipperzero

 Updated Dec 03, 2026
 C

### shreyas-malhotra / ctf\_challenges

Star  0

A collection of CTF challenges I developed.

challenge challenges cybersecurity ctf capture-the-flag cyber-security ctfs ctf-challenges

 Updated May 15, 2024
 C

ctfcup-2019-taskbased

8. **Collection: Capture The Flag (CTF) and Cyber Security Resources · GitHub**
   URL: https://github.com/collections/ctf-cybersec-resources
   Snippet: 8070   1750

# google / google-ctf

Google CTF

5012   594    Python

# laramies / theHarvester

E-mails, subdomains and names Harvester - OSINT

17191   2563    Python

# orangetw / My-CTF-Web-Challenges

Collection of CTF Web challenges I made

2858   480    PHP

 

You can’t perform that action at this time. [...] A collections of tools, scripts, write-ups, and other essentials on GitHub that can help you improve your Cyber Security skills and ace your next CTF challenge.

Capture The Flag (CTF) and Cyber Security Resources

# swisskyrepo / PayloadsAllTheThings

A list of useful payloads and bypass for Web Application Security and Pentest/CTF

80347   17316    Python

# vitalysim / Awesome-Hacking-Resources

A collection of hacking / penetration testing resources to make you better!

17353   2220 [...] Skip to content   
 

## Navigation Menu

Sign in

Appearance settings

Sign in

Sign up

Appearance settings

You signed in with another tab or window. Reload to refresh your session. You signed out in another tab or window. Reload to refresh your session. You switched accounts on another tab or window. Reload to refresh your session. Dismiss alert

{{ message }}

Collection

# Capture The Flag (CTF) and Cyber Security Resources


``````````

## STDERR

(empty)
