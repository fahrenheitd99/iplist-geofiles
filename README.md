# IPLIST GEOFILES
<!-- README-I18N:START -->
**English** | [Русский](./README.ru.md)
<!-- README-I18N:END -->

---

automated build system for **geosite.dat** and **geoip.dat** for routing. auto-updated every 2 days.

---

<img width="1315" height="492" alt="image" src="https://github.com/user-attachments/assets/f7e260fe-d9f3-4b14-8e64-28db39fda4f5" />

---

### links

| File | GitHub Raw | jsDelivr CDN |
| :--- | :--- | :--- |
| **`geosite.dat`** | https://raw.githubusercontent.com/fahrenheitd99/iplist-geofiles/main/geosite.dat | https://cdn.jsdelivr.net/gh/fahrenheitd99/iplist-geofiles@main/geosite.dat |
| **`geoip.dat`** | https://raw.githubusercontent.com/fahrenheitd99/iplist-geofiles/main/geoip.dat | https://cdn.jsdelivr.net/gh/fahrenheitd99/iplist-geofiles@main/geoip.dat |

---

### all categories:

<details>
<summary><b>geosite.dat</b></summary>
<br>

<ul>
  <li><code>PRIVATE</code></li>
  <li><code>STEAM</code></li>
  <li><code>ROBLOX</code></li>
  <li><code>AI</code></li>
  <li><code>DEEPSEEK</code></li>
  <li><code>ANIME</code></li>
  <li><code>ART</code></li>
  <li><code>CASINO</code></li>
  <li><code>DISCORD</code></li>
  <li><code>EDUCATION</code></li>
  <li><code>GAMES</code></li>
  <li><code>MESSENGERS</code></li>
  <li><code>MUSIC</code></li>
  <li><code>NEWS</code></li>
  <li><code>PORN</code></li>
  <li><code>SOCIALS</code></li>
  <li><code>4PDA</code></li>
  <li><code>TIKTOK</code></li>
  <li><code>TWITSKY</code></li>
  <li><code>REDDIT</code></li>
  <li><code>GITHUB</code></li>
  <li><code>TOOLS</code></li>
  <li><code>TOOLSALL</code></li>
  <li><code>TORRENTSITES</code></li>
  <li><code>VIDEO</code></li>
  <li><code>YOUTUBE</code></li>
  <li><code>CLOUDFLARE</code></li>
  <li><code>AMAZON</code></li>
  <li><code>ADOBE</code></li>
  <li><code>APPLE</code></li>
  <li><code>GOOGLE</code></li>

  <li>
    <details>
      <summary><code>LINUX</code></summary>
      <br>
      <ul>
        <li><code>OPENWRT</code></li>
        <li><code>UBUNTU</code></li>
        <li><code>FEDORA</code></li>
        <li><code>ARCH</code></li>
        <li><code>MANJARO</code></li>
        <li><code>OPENSUSE</code></li>
        <li><code>DEBIAN</code></li>
        <li><code>GENTOO</code></li>
        <li><code>ALPINE</code></li>
        <li><code>NIXOS</code></li>
        <li><code>POPOS</code></li>
        <li><code>MINT</code></li>
        <li><code>ROCKY</code></li>
        <li><code>ALMA</code></li>
        <li><code>CENTOS</code></li>
        <li><code>KDE</code></li>
        <li><code>GNOME</code></li>
      </ul>
    </details>
  </li>

  <li>
    <details>
      <summary><code>WINDOWS</code></summary>
      <br>
      <ul>
        <li><code>WINUPD</code></li>
        <li><code>MICROSOFT</code></li>
        <li><code>MSEDGE</code></li>
        <li><code>WINSPY</code></li>
      </ul>
    </details>
  </li>

  <li><code>RUSSIA</code></li>
  <li><code>VK</code></li>
  <li><code>YANDEX</code></li>
</ul>

</details>

<details>
<summary><b>geoip.dat</b></summary>
<br>

<ul>
  <li><code>TELEGRAM</code></li>
  <li><code>DISCORD</code></li>
  <li><code>WHATSAPP</code></li>
  <li><code>SIGNAL</code></li>
</ul>

</details>

---

<details>
<summary><b>ruleset for Fluffify, v2rayNG and v2rayN (click to expand)</b></summary>

<br>

**domain Strategy:** IPIfNonMatch

**rules source:** https://raw.githubusercontent.com/fahrenheitd99/iplist-geofiles/main/rules/v2rayn-rules.json

**raw JSON**:
```json
[{"enabled":true,"id":"718d3da3-9d07-4cd1-b644-7f855cd988ed","locked":false,"outboundTag":"direct","protocol":["bittorrent"],"remarks":"bittorrent"},{"enabled":true,"id":"d3e97adf-1250-427f-9eb5-e096bdb240b9","ip":["geoip:private"],"locked":false,"outboundTag":"direct","remarks":"private ip"},{"domain":["geosite:private"],"enabled":true,"id":"c0a23dff-8492-4fd2-93a5-0b9e899d6d6f","locked":false,"outboundTag":"direct","remarks":"private domains"},{"domain":["geosite:ai","geosite:anime","geosite:art","geosite:casino","geosite:discord","geosite:education","geosite:games","geosite:messengers","geosite:music","geosite:news","geosite:porn","geosite:twitsky","geosite:socials","geosite:4pda","geosite:tools","geosite:torrentsites","geosite:video","geosite:youtube"],"enabled":true,"id":"1e003398-2401-40fc-b0d3-9fdccd5bfa13","ip":["geoip:telegram","geoip:discord"],"locked":false,"outboundTag":"proxy","remarks":"domains"},{"enabled":true,"id":"e2437961-7940-40b8-9360-67910e1d2761","ip":["geoip:telegram","geoip:discord","geoip:whatsapp","geoip:signal"],"locked":false,"outboundTag":"proxy","remarks":"ip"},{"enabled":true,"id":"cf85a8c9-3b7f-45e2-84ff-4a2b4a831340","locked":false,"outboundTag":"direct","port":"0-65535","remarks":"other"}]
```
</details>

**data sources:** https://iplist.opencck.org • https://beta.iplist.opencck.org • https://russia.iplist.opencck.org


