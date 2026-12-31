package main

import (
	"bufio"
	"fmt"
	"net"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/xtls/xray-core/app/router"
	"google.golang.org/protobuf/proto"
)

type CategoryRule struct {
	Tag           string
	BaseURLs      []string
	CustomDomains []string
	CustomCIDRs   []string
}

func opencckGroup(domain, group string) string {
	return fmt.Sprintf("https://%s/?format=text&data=domains&wildcard=1&group=%s", domain, group)
}

// categories — источник geosite.dat
var categories = []CategoryRule{
	{
		Tag: "PRIVATE",
		CustomDomains: []string{
			"home.arpa",
			"router.asus.com",
			"tplinkwifi.net",
			"openwrt.lan",
			"my.router",
		},
	},
	{
		Tag: "STEAM",
		BaseURLs: []string{
			"https://beta.iplist.opencck.org/?format=text&data=domains&wildcard=1&site=steampowered.com",
		},
	},
	{
		Tag: "ROBLOX",
		BaseURLs: []string{
			"https://beta.iplist.opencck.org/?format=text&data=domains&wildcard=1&site=roblox.com",
		},
	},
	{
		Tag: "AI",
		BaseURLs: []string{
			"https://iplist.opencck.org/?format=text&data=domains&wildcard=1&site=aistudio.google.com&site=canva.com&site=chatgpt.com&site=claude.ai&site=copilot&site=cursor.com&site=deepl.com&site=elevenlabs.io&site=grammarly.com&site=grok.com&site=kilo.ai&site=meta.ai&site=notebooklm.google&site=perplexity.ai&site=pollo.ai&site=stitch.withgoogle.com",
			"https://beta.iplist.opencck.org/?format=text&data=domains&wildcard=1&site=google%40aistudio&site=google%40google-gemini&site=google%40notebooklm",
		},
	},
	{
		Tag: "DEEPSEEK",
		BaseURLs: []string{
			"https://iplist.opencck.org/?format=text&data=domains&wildcard=1&site=deepseek.com",
		},
	},
	{
		Tag: "ANIME",
		BaseURLs: []string{
			"https://iplist.opencck.org/?format=text&data=domains&wildcard=1&site=amedia.site&site=anidub.pro&site=anilibria.tv&site=animego.org&site=animevost.org&site=bato.to&site=crunchyroll.com&site=hentailib.me&site=jut.su&site=kara.su&site=kodik.info&site=mangahub.ru&site=mangapark.net&site=myanimelist.net&site=nyaa.land&site=nyaa.si&site=shikimori.one&site=yummyanime.tv",
			"https://beta.iplist.opencck.org/?format=text&data=domains&wildcard=1&site=aniliberty.top&site=mangalib.me",
		},
	},
	{
		Tag: "ART",
		BaseURLs: []string{
			"https://iplist.opencck.org/?format=text&data=domains&wildcard=1&site=archiveofourown.org&site=danbooru.donmai.us&site=deviantart.com&site=e621.net&site=ficbook.net&site=gelbooru.com&site=hentaichan.live&site=infinitenovel.eu&site=pixabay.com&site=pixiv.net&site=rulate.ru&site=vndb.org&site=younettranslate.com",
			"https://beta.iplist.opencck.org/?format=text&data=domains&wildcard=1&site=wattpad.com",
		},
		CustomDomains: []string{
			"furry34.com",
			"regexp:\\.booru\\.org$",
		},
	},
	{
		Tag: "CASINO",
		BaseURLs: []string{
			"https://iplist.opencck.org/?format=text&data=domains&wildcard=1&site=7k.casino&site=combotech&site=vavada.com",
		},
	},
	{
		Tag: "DISCORD",
		BaseURLs: []string{
			"https://iplist.opencck.org/?format=text&data=domains&wildcard=1&site=discord.com&site=discord.gg&site=discord.media",
		},
	},
	{
		Tag: "EDUCATION",
		BaseURLs: []string{
			"https://iplist.opencck.org/?format=text&data=domains&wildcard=1&site=duolingo.com&site=flibusta.is&site=ieee.org&site=mrakopedia.net&site=refactoring.guru&site=wikiart.org&site=znanija.com&site=chess.com&site=jetbrains.com&site=jetbrains%40cdn&site=jetbrains%40grazie.ai&site=aave.com&site=euler.finance&site=morpho.org&site=wise.com",
			"https://iplist.opencck.org/?format=text&data=domains&wildcard=1&site=babook.org&site=ralphlauren.eu&site=ui.com",
		},
	},
	{
		Tag: "GAMES",
		BaseURLs: []string{
			"https://iplist.opencck.org/?format=text&data=domains&wildcard=1&site=arma2&site=heroes.thelazy.net&site=itch.io&site=modrinth.com&site=nexusmods.com",
			"https://beta.iplist.opencck.org/?format=text&data=domains&wildcard=1&site=blitz.gg&site=brawlstars.com&site=centurygame.com&site=ea.com%40battlefield1&site=ea.com%40battlefield2042&site=ea.com%40cdn&site=epicgames.com&site=leagueoflegends.com&site=umamusume.com&site=r.e.p.o",
		},
	},
	{
		Tag: "MESSENGERS",
		BaseURLs: []string{
			"https://iplist.opencck.org/?format=text&data=domains&wildcard=1&site=messenger.com&site=signal.org&site=viber.com&site=whatsapp.com&site=zello.com&site=telegram.org",
			"https://beta.iplist.opencck.org/?format=text&data=domains&wildcard=1&site=slack.com",
		},
	},
	{
		Tag: "MUSIC",
		BaseURLs: []string{
			"https://iplist.opencck.org/?format=text&data=domains&wildcard=1&site=deezer.com&site=last.fm&site=musicbrainz.org&site=soundcloud.com&site=spotify.com&site=tidal.com",
		},
	},
	{
		Tag: "NEWS",
		BaseURLs: []string{
			"https://iplist.opencck.org/?format=text&data=domains&wildcard=1&site=agents.media&site=agentura.ru&site=bbc.com&site=bellingcat.com&site=cherta.media&site=colta.ru&site=currenttime.tv&site=dept.one&site=doxa.team&site=dw.com&site=echofm.online&site=ehorussia.com&site=ej.ru&site=euronews.com&site=exler.ru&site=golosameriki.com&site=gordonua.com&site=gulagu.net&site=holod.media&site=hrw.org&site=istories.media&site=kasparov.ru&site=kavkaz-uzel.eu&site=korrespondent.net&site=krymr.com&site=meduza.io&site=memohrc.org&site=moscowtimes.ru&site=navalny.com&site=newtimes.ru&site=novayagazeta.ru&site=ovd.info&site=paperpaper.ru&site=polit.ru&site=proekt.media&site=prostovpn.org&site=radiosvoboda.org&site=semnasem.org&site=svoboda.org&site=tayga.info&site=the-village.ru&site=theins.ru&site=thetruestory.news&site=tvrain.ru&site=unian.net&site=verstka.media&site=vot-tak.tv&site=zona.media",
		},
		CustomDomains: []string{
			"regexp:\\.ua$",
		},
	},
	{
		Tag: "PORN",
		BaseURLs: []string{
			"https://iplist.opencck.org/?format=text&data=domains&wildcard=1&site=beeg.com&site=f95zone.to&site=hqporner.com&site=kemono.cr&site=pornhub.com&site=pornolab.net&site=reddxxx.com&site=redgifs.com&site=redtube.com&site=rule34.xxx&site=xhamster.com&site=xhamsterlive.com&site=xnxx-ru.com&site=xvideos.com",
		},
		CustomDomains: []string{
			"noodlemagazine.com",
		},
	},
	{
		Tag: "SOCIALS",
		BaseURLs: []string{
			"https://iplist.opencck.org/?format=text&data=domains&wildcard=1&site=cwer.ws&site=facebook.com&site=hornet.com&site=linkedin.com&site=patreon.com&site=quora.com&site=ru-board.com&site=snapchat.com&site=instagram.com",
		},
	},
	{
		Tag: "4PDA",
		BaseURLs: []string{
			"https://iplist.opencck.org/?format=text&data=domains&wildcard=1&site=4pda.to",
		},
	},
	{
		Tag: "TIKTOK",
		BaseURLs: []string{
			"https://iplist.opencck.org/?format=text&data=domains&wildcard=1&site=tiktok.com",
		},
	},
	{
		Tag: "TWITSKY",
		BaseURLs: []string{
			"https://iplist.opencck.org/?format=text&data=domains&wildcard=1&site=x.com",
			"https://beta.iplist.opencck.org/?format=text&data=domains&wildcard=1&site=bsky.app",
		},
	},
	{
		Tag: "REDDIT",
		BaseURLs: []string{
			"https://beta.iplist.opencck.org/?format=text&data=domains&wildcard=1&site=reddit.com",
		},
	},
	{
		Tag: "GITHUB",
		BaseURLs: []string{
			"https://beta.iplist.opencck.org/?format=text&data=domains&wildcard=1&site=github.com",
		},
	},
	{
		Tag: "TOOLS",
		BaseURLs: []string{
			"https://iplist.opencck.org/?format=text&data=domains&wildcard=1&site=10minutemail.com&site=9proxy.com&site=bestchange.ru&site=linktr.ee&site=miro.com&site=proton.me&site=proxy6.net&site=proxyline.net&site=notion.so&site=notepad-plus-plus.org&site=sentry.io&site=strava.com&site=tuta.com&site=whoop.com&site=wikidot.com&site=zapier.com&site=beeble.com&site=naukri.com&site=trainingpeaks.com",
			"https://beta.iplist.opencck.org/?format=text&data=domains&wildcard=1&site=speedtest.net",
		},
		CustomDomains: []string{
			"startpage.com",
			"startpage.eu",
			"startpage.net",
			"startpage.org",
			"startpage.info",
			"startpage.nl",
			"startpage.de",
			"startpage.fr",
			"startpage.es",
			"startpage.it",
			"startpage.ca",
			"startpage.co.uk",
			"ixquick.com",
			"ixquick.eu",
			"ixquick.net",
			"ixquick.org",
			"ixquick.info",
			"ixquick.nl",
			"ixquick.de",
			"ixquick.fr",
			"ixquick.co.uk",
			"startmail.com",
			"startmail.eu",
		},
	},
	{
		Tag: "TOOLSALL",
		BaseURLs: []string{
			"https://iplist.opencck.org/?format=text&data=domains&wildcard=1&site=10minutemail.com&site=9proxy.com&site=bestchange.ru&site=linktr.ee&site=miro.com&site=proton.me&site=proxy6.net&site=proxyline.net&site=notion.so&site=notepad-plus-plus.org&site=sentry.io&site=strava.com&site=tuta.com&site=whoop.com&site=wikidot.com&site=zapier.com&site=beeble.com&site=naukri.com&site=trainingpeaks.com&site=aida64.com&site=anydesk.com&site=autodesk.com&site=basecamp.com&site=capcut.com&site=clickup.com&site=connect.garmin.com&site=fastpic.org&site=fatsecret.com&site=fmhy.net&site=make.com&site=medium.com&site=myheritage.com&site=sankakucomplex.com",
			"https://beta.iplist.opencck.org/?format=text&data=domains&wildcard=1&site=speedtest.net&site=aidungeon.com&site=cohere.com&site=figma.com&site=mega.io&site=themeforest.net&site=yootheme.com",
		},
	},
	{
		Tag: "TORRENTSITES",
		BaseURLs: []string{
			"https://iplist.opencck.org/?format=text&data=domains&wildcard=1&site=deepseek.com&site=1337x.to&site=booktracker.org&site=filmitorrent.net&site=freetp.org&site=kinozal.me&site=newstudio.tv&site=nnmclub.to&site=rustorka.com&site=rutor.info&site=rutracker.org&site=thepiratebay.org&site=torrent.by",
		},
	},
	{
		Tag: "VIDEO",
		BaseURLs: []string{
			"https://iplist.opencck.org/?format=text&data=domains&wildcard=1&site=deepseek.com&site=daramalive.life&site=doramy.club&site=filmix.fm&site=hdrezka.ag&site=kino.watch&site=kinobase.org&site=kinovod.pro&site=kinozal.tv&site=lostfilm.tv&site=netflix.com&site=seasonvar.ru&site=stremio.com&site=themoviedb.org&site=zeflix.online",
			"https://beta.iplist.opencck.org/?format=text&data=domains&wildcard=1&site=antifriz.tv",
		},
	},
	{
		Tag: "YOUTUBE",
		BaseURLs: []string{
			"https://iplist.opencck.org/?format=text&data=domains&wildcard=1&site=revanced.app&site=youtube.com",
		},
	},
	{
		Tag: "CLOUDFLARE",
		BaseURLs: []string{
			"https://beta.iplist.opencck.org/?format=text&data=domains&wildcard=1&site=cloudflare.com",
		},
	},
	{
		Tag: "AMAZON",
		BaseURLs: []string{
			"https://beta.iplist.opencck.org/?format=text&data=domains&wildcard=1&site=amazon.com&site=amazon%40cloudfront.net&site=amazon%40hls.live-video.net&site=amazon%40live-video.net&site=amazon%40playlist.live-video.net&site=amazon%40signin.aws&site=chime.aws&site=kick.com&site=kick%40live-video.net",
		},
	},
	{
		Tag: "ADOBE",
		BaseURLs: []string{
			"https://beta.iplist.opencck.org/?format=text&data=domains&wildcard=1&site=adobe.com&site=adobe%40activation&site=adobe%40admin&site=adobe%40authentication&site=adobe%40behance&site=adobe%40cloud&site=adobe%40deploy&site=adobe%40podcast&site=adobe%40updater",
		},
	},
	{
		Tag: "APPLE",
		BaseURLs: []string{
			"https://beta.iplist.opencck.org/?format=text&data=domains&wildcard=1&site=apple.com&site=apple%40appstore.com&site=apple%40device&site=apple%40icloud.com&site=apple%40itunes.com&site=apple%40metrics&site=apple%40opensource&site=apple%40other&site=apple%40shazam.com&site=apple%40tech",
		},
	},
	{
		Tag: "GOOGLE",
		BaseURLs: []string{
			"https://beta.iplist.opencck.org/?format=text&data=domains&wildcard=1&site=google.com&site=google%40android&site=google%40blogspot&site=google%40firebase&site=google%40flutter.dev&site=google%40go.dev&site=google%40google-ads&site=google%40google-play&site=google%40google-registry&site=google%40google-scholar&site=google%40google-trust-services&site=google%40googleapis.com&site=google%40googlefcm&site=google%40googleusercontent.com&site=google%40kaggle&site=google%40opensourceinsights&site=google%40other",
		},
	},
	{
		Tag: "OPENWRT",
		CustomDomains: []string{
			"openwrt.org",
		},
	},
	{
		Tag: "UBUNTU",
		CustomDomains: []string{
			"ubuntu.com",
			"launchpad.net",
		},
	},
	{
		Tag: "FEDORA",
		CustomDomains: []string{
			"fedoraproject.org",
			"getfedora.org",
		},
	},
	{
		Tag: "ARCH",
		CustomDomains: []string{
			"archlinux.org",
		},
	},
	{
		Tag: "MANJARO",
		CustomDomains: []string{
			"manjaro.org",
		},
	},
	{
		Tag: "OPENSUSE",
		CustomDomains: []string{
			"opensuse.org",
		},
	},
	{
		Tag: "DEBIAN",
		CustomDomains: []string{
			"debian.org",
		},
	},
	{
		Tag: "GENTOO",
		CustomDomains: []string{
			"gentoo.org",
		},
	},
	{
		Tag: "ALPINE",
		CustomDomains: []string{
			"alpinelinux.org",
		},
	},
	{
		Tag: "NIXOS",
		CustomDomains: []string{
			"nixos.org",
			"nixos.cachix.org",
		},
	},
	{
		Tag: "POPOS",
		CustomDomains: []string{
			"system76.com",
		},
	},
	{
		Tag: "MINT",
		CustomDomains: []string{
			"linuxmint.com",
		},
	},
	{
		Tag: "ROCKY",
		CustomDomains: []string{
			"rockylinux.org",
		},
	},
	{
		Tag: "ALMA",
		CustomDomains: []string{
			"almalinux.org",
		},
	},
	{
		Tag: "CENTOS",
		CustomDomains: []string{
			"centos.org",
		},
	},
	{
		Tag: "KDE",
		CustomDomains: []string{
			"kde.org",
			"kde-look.org",
			"opendesktop.org",
		},
	},
	{
		Tag: "GNOME",
		CustomDomains: []string{
			"gnome.org",
		},
	},
	{
		Tag: "WINUPD",
		CustomDomains: []string{
			"windowsupdate.com",
			"windowsupdate.microsoft.com",
		},
	},
	{
		Tag: "MICROSOFT",
		CustomDomains: []string{
			"microsoft.com",
			"microsoftstore.com",
		},
	},
	{
		Tag: "MSEDGE",
		CustomDomains: []string{
			"msftconnecttest.com",
		},
	},
	{
		Tag: "WINSPY",
		CustomDomains: []string{
			"events.data.microsoft.com",
			"vortex.data.microsoft.com",
			"watson.telemetry.microsoft.com",
		},
	},
	{
		Tag: "LINUX",
		CustomDomains: []string{
			"openwrt.org",
			"ubuntu.com",
			"launchpad.net",
			"fedoraproject.org",
			"getfedora.org",
			"archlinux.org",
			"manjaro.org",
			"opensuse.org",
			"debian.org",
			"gentoo.org",
			"alpinelinux.org",
			"nixos.org",
			"nixos.cachix.org",
			"system76.com",
			"linuxmint.com",
			"rockylinux.org",
			"almalinux.org",
			"centos.org",
			"kde.org",
			"kde-look.org",
			"opendesktop.org",
			"gnome.org",
		},
	},
	{
		Tag: "WINDOWS",
		CustomDomains: []string{
			"windowsupdate.com",
			"windowsupdate.microsoft.com",
			"microsoft.com",
			"microsoftstore.com",
			"msftconnecttest.com",
			"events.data.microsoft.com",
			"vortex.data.microsoft.com",
			"watson.telemetry.microsoft.com",
		},
	},
	{
		Tag: "RUSSIA",
		BaseURLs: []string{
			opencckGroup("russia.iplist.opencck.org", "russia"),
		},
	},
	{
		Tag: "VK",
		BaseURLs: []string{
			opencckGroup("russia.iplist.opencck.org", "vk"),
		},
	},
	{
		Tag: "YANDEX",
		BaseURLs: []string{
			opencckGroup("russia.iplist.opencck.org", "yandex"),
		},
	},
}

// geoipCategories — источник geoip.dat
var geoipCategories = []CategoryRule{
	{
		Tag: "PRIVATE",
		CustomCIDRs: []string{
			"127.0.0.0/8",
			"10.0.0.0/8",
			"172.16.0.0/12",
			"192.168.0.0/16",
			"100.64.0.0/10",
			"169.254.0.0/16",
			"224.0.0.0/4",
			"240.0.0.0/4",
			"255.255.255.255/32",
		},
	},
	{
		Tag: "WHATSAPP",
		BaseURLs: []string{
			"https://iplist.opencck.org/?format=text&data=cidr4&site=whatsapp.com",
		},
	},
	{
		Tag: "SIGNAL",
		BaseURLs: []string{
			"https://iplist.opencck.org/?format=text&data=cidr4&site=signal.org",
		},
	},
	{
		Tag: "DISCORD",
		BaseURLs: []string{
			"https://iplist.opencck.org/?format=text&data=cidr4&site=discord.com&site=discord.gg&site=discord.media",
		},
	},
	{
		Tag: "TELEGRAM",
		BaseURLs: []string{
			"https://iplist.opencck.org/?format=text&data=cidr4&site=telegram.org",
		},
	},
}

var domainPattern = regexp.MustCompile(`^([a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?\.)+[a-zA-Z]{2,}$`)

func main() {
	client := &http.Client{Timeout: 40 * time.Second}

	var geoSiteEntries []*router.GeoSite
	var geoIPEntries []*router.GeoIP

	// geosite.dat
	for _, cat := range categories {
		tag := strings.ToUpper(cat.Tag)
		uniqueDomains := make(map[string]bool)

		for _, baseURL := range cat.BaseURLs {
			domainURL := transformURL(baseURL, "domains")
			domains, err := fetchAndCleanDomains(client, domainURL)
			if err != nil {
				continue
			}
			for _, d := range domains {
				uniqueDomains[d] = true
			}
			time.Sleep(300 * time.Millisecond)
		}

		for _, customDomain := range cat.CustomDomains {
			if isValidXrayDomain(customDomain) {
				uniqueDomains[customDomain] = true
			}
		}

		if len(uniqueDomains) > 0 {
			domainList := make([]string, 0, len(uniqueDomains))
			for d := range uniqueDomains {
				domainList = append(domainList, d)
			}
			geoSiteEntries = append(geoSiteEntries, buildGeoSiteEntry(tag, domainList))
		}
	}

	// geoip.dat
	for _, cat := range geoipCategories {
		tag := strings.ToUpper(cat.Tag)
		uniqueCIDRs := make(map[string]bool)

		for _, baseURL := range cat.BaseURLs {
			cidr4URL := transformURL(baseURL, "cidr4")
			cidrs4, err := fetchLines(client, cidr4URL)
			if err != nil {
				continue
			}
			for _, c := range cidrs4 {
				uniqueCIDRs[c] = true
			}
			time.Sleep(300 * time.Millisecond)
		}

		for _, customCIDR := range cat.CustomCIDRs {
			uniqueCIDRs[customCIDR] = true
		}

		if len(uniqueCIDRs) > 0 {
			cidrList := make([]string, 0, len(uniqueCIDRs))
			for c := range uniqueCIDRs {
				cidrList = append(cidrList, c)
			}
			ipEntry, err := buildGeoIPEntry(tag, cidrList)
			if err == nil && len(ipEntry.Cidr) > 0 {
				geoIPEntries = append(geoIPEntries, ipEntry)
			}
		}
	}

	if len(geoSiteEntries) > 0 {
		siteList := &router.GeoSiteList{Entry: geoSiteEntries}
		if err := saveProto("geosite.dat", siteList); err != nil {
			fmt.Fprintln(os.Stderr, "save geosite.dat:", err)
			os.Exit(1)
		}
	}

	if len(geoIPEntries) > 0 {
		ipList := &router.GeoIPList{Entry: geoIPEntries}
		if err := saveProto("geoip.dat", ipList); err != nil {
			fmt.Fprintln(os.Stderr, "save geoip.dat:", err)
			os.Exit(1)
		}
	}
}

func transformURL(baseURL string, dataType string) string {
	u := strings.Replace(baseURL, "format=json", "format=text", -1)

	if strings.Contains(u, "data=") {
		re := regexp.MustCompile(`data=[^&]+`)
		u = re.ReplaceAllString(u, "data="+dataType)
	} else {
		if strings.Contains(u, "?") {
			u += "&data=" + dataType
		} else {
			u += "?data=" + dataType
		}
	}

	return u
}

func fetchLines(client *http.Client, url string) ([]string, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) Xray-GeoData-Builder/1.0")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("http status %d", resp.StatusCode)
	}

	var lines []string
	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" && !strings.HasPrefix(line, "#") {
			lines = append(lines, line)
		}
	}
	return lines, scanner.Err()
}

func fetchAndCleanDomains(client *http.Client, url string) ([]string, error) {
	rawLines, err := fetchLines(client, url)
	if err != nil {
		return nil, err
	}

	var cleanDomains []string
	for _, line := range rawLines {
		if isValidXrayDomain(line) {
			cleanDomains = append(cleanDomains, line)
		}
	}
	return cleanDomains, nil
}

func isValidXrayDomain(line string) bool {
	if strings.HasPrefix(line, "full:") {
		val := line[5:]
		return domainPattern.MatchString(val)
	}
	if strings.HasPrefix(line, "domain:") {
		val := line[7:]
		return domainPattern.MatchString(val)
	}
	if strings.HasPrefix(line, "keyword:") {
		return true
	}
	if strings.HasPrefix(line, "regexp:") {
		_, err := regexp.Compile(line[7:])
		return err == nil
	}

	// Поддержка wildcard-доменов вида "*.example.com"
	if strings.HasPrefix(line, "*.") {
		return domainPattern.MatchString(line[2:])
	}

	return domainPattern.MatchString(line)
}

func buildGeoSiteEntry(tag string, lines []string) *router.GeoSite {
	geo := &router.GeoSite{
		CountryCode: tag,
		Domain:      make([]*router.Domain, 0, len(lines)),
	}

	for _, line := range lines {
		dType := router.Domain_Domain // по умолчанию — wildcard
		val := line

		switch {
		case strings.HasPrefix(line, "full:"):
			// Игнорируем "full:", делаем wildcard
			dType = router.Domain_Domain
			val = line[5:]
		case strings.HasPrefix(line, "domain:"):
			dType = router.Domain_Domain
			val = line[7:]
		case strings.HasPrefix(line, "regexp:"):
			dType = router.Domain_Regex
			val = line[7:]
		case strings.HasPrefix(line, "keyword:"):
			dType = router.Domain_Plain
			val = line[8:]
		case strings.HasPrefix(line, "*."):
			// wildcard-домен с "*." — убираем "*." и оставляем Domain_Domain
			dType = router.Domain_Domain
			val = line[2:]
		}

		geo.Domain = append(geo.Domain, &router.Domain{
			Type:  dType,
			Value: val,
		})
	}
	return geo
}

func buildGeoIPEntry(tag string, lines []string) (*router.GeoIP, error) {
	geo := &router.GeoIP{
		CountryCode: tag,
		Cidr:        make([]*router.CIDR, 0, len(lines)),
	}

	for _, line := range lines {
		cidr, err := parseCIDR(line)
		if err != nil {
			continue
		}
		geo.Cidr = append(geo.Cidr, cidr)
	}
	return geo, nil
}

func parseCIDR(line string) (*router.CIDR, error) {
	ip, ipnet, err := net.ParseCIDR(line)
	if err != nil {
		ip = net.ParseIP(line)
		if ip == nil {
			return nil, fmt.Errorf("invalid ip")
		}
		if ip.To4() != nil {
			_, ipnet, _ = net.ParseCIDR(line + "/32")
		} else {
			return nil, fmt.Errorf("ignoring ipv6")
		}
	}

	ip4 := ip.To4()
	if ip4 == nil {
		return nil, fmt.Errorf("ignoring ipv6")
	}

	prefix, _ := ipnet.Mask.Size()
	return &router.CIDR{
		Ip:     ip4,
		Prefix: uint32(prefix),
	}, nil
}

func saveProto(path string, m proto.Message) error {
	data, err := proto.Marshal(m)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
