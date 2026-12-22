"use strict";
// Danish and English. {x} is replaced by a value.
const TEXT = {
  da: {
    count: "{n} cookies i browseren", thisSite: "Husk {s}", thisSiteOff: "Åbn en hjemmeside for at kunne huske den her.",
    tabNow: "Nu", tabGrave: "Kirkegård", stays: "bliver", goes: "ryger ud", empty: "Ingen cookies. Her er helt stille.",
    bury: "Begrav {n} cookies", nothing: "Intet at begrave", sure: "Er du sikker? Du bliver logget ud alle steder uden flueben, og det, siderne selv har gemt (kladder, indstillinger), ryger også.", yes: "Ja, begrav dem", no: "Fortryd",
    done: "{n} cookies fjernet. Smell. Bad.", left: "{n} ville ikke fjernes, eller kom igen med det samme.", back: "Åbne sider kan lave nye med det samme. Luk fanerne først, hvis der skal være helt tomt.",
    keepAria: "Husk {s}", loginHint: "login?", needs: "{a} bruger normalt {b} til login. Sæt også flueben ved {b}, hvis du vil forblive logget ind.",
    trackerGo: "{n} trackere ryger ud, også her",
    graveEmpty: "Ingen gravsten endnu.", graveIntro: "Kun navn og ejer på kendte trackere gemmes, aldrig hvilken side de kom fra. Ukendt betyder hverken farlig eller ufarlig.", total: "{n} cookies begravet i alt",
    lived: "ville have levet {t} endnu", rest: "{n} mere var login, sikkerhed, indstillinger eller siders egne cookies.", unknownStone: "Den ukendte cookie", unknownN: "{n} hviler her", livedS: "ville være død med browseren", times: "{n} gange", clear: "Jævn kirkegården med jorden",
    door: "Nej-boks.", doorOff: "Slukket. Cookies sendes som normalt.", doorOn: "Tændt. Sagt nej {n} gange, klippet {c} opkald.", doorHint: "Sider uden flueben får ingen cookies retur. Virker en side ikke, eller vil du logge ind, så sæt flueben ved den og genindlæs.",
    buryDrawers: "Tøm skufferne", drawers: "Firefox er også bedt om at tømme skufferne.",
    limits: "Skuffer = det, sider selv gemmer i browseren. Cachen røres ikke. Nej-boksen stopper kun kendte trackere og cookies, ikke al sporing. Ser kun denne Firefox.",
    error: "Noget gik galt: {e}",
    year: ["år", "år"], month: ["måned", "måneder"], day: ["dag", "dage"], hour: ["time", "timer"], minute: ["minut", "minutter"], ends: "Udløber om {t}.", session: "Lever til browseren lukker.",
    cls: { analytics: "statistik", advertising: "reklame", tracking: "sporing", suspicious: "mistænkelig", security: "sikkerhed", login: "måske login", preference: "indstilling", unknown: "ukendt" },
    why: { known: "Kendt cookie fra {o}.", db: "Navnet passer på en cookie fra {o}.", trackerDomain: "Kommer fra {o}, som lever af reklamer eller sporing.", thirdParty: "Lagt af en anden end den side, du besøgte.", long: "Lever over et år.", id: "Ligner et unikt nummer.",
      csrf: "Navnet ligner en, der beskytter formularer.", loginName: "Navnet ligner et login. Det er et gæt.", prefix: "Sat med ekstra beskyttelse.", none: "Vi ved ikke, hvad den gør. Ukendt er ikke det samme som farlig." }
  },
  en: {
    count: "{n} cookies in this browser", thisSite: "Remember {s}", thisSiteOff: "Open a website to be able to remember it here.",
    tabNow: "Now", tabGrave: "Graveyard", stays: "stay", goes: "go", empty: "No cookies. All quiet here.",
    bury: "Bury {n} cookies", nothing: "Nothing to bury", sure: "Are you sure? You will be logged out everywhere without a tick, and what the sites stored themselves (drafts, settings) goes too.", yes: "Yes, bury them", no: "Cancel",
    done: "{n} cookies removed. Smell. Bad.", left: "{n} could not be removed, or came straight back.", back: "Open pages can make new ones at once. Close the tabs first if you want it completely empty.",
    keepAria: "Remember {s}", loginHint: "login?", needs: "{a} usually uses {b} for logging in. Tick {b} too if you want to stay logged in.",
    trackerGo: "{n} trackers go, here too",
    graveEmpty: "No headstones yet.", graveIntro: "Only name and owner of known trackers are stored, never which site they came from. Unknown means neither dangerous nor harmless.", total: "{n} cookies buried in total",
    lived: "had {t} left to live", rest: "{n} more were logins, security, settings or sites' own cookies.", unknownStone: "The unknown cookie", unknownN: "{n} rest here", livedS: "would have died with the browser", times: "{n} times", clear: "Level the graveyard",
    door: "No box.", doorOff: "Off. Cookies are sent as usual.", doorOn: "On. Said no {n} times, cut {c} calls.", doorHint: "Sites without a tick get no cookies back. If a site breaks, or you want to log in, tick it and reload.",
    buryDrawers: "Empty the drawers", drawers: "Also asked Firefox to empty the drawers.",
    limits: "Drawers = what sites store in the browser themselves. The cache is not touched. The no box stops cookies and known trackers, not all tracking. Only sees this Firefox.",
    error: "Something went wrong: {e}",
    year: ["year", "years"], month: ["month", "months"], day: ["day", "days"], hour: ["hour", "hours"], minute: ["minute", "minutes"], ends: "Expires in {t}.", session: "Lives until the browser closes.",
    cls: { analytics: "analytics", advertising: "advertising", tracking: "tracking", suspicious: "suspicious", security: "security", login: "maybe login", preference: "setting", unknown: "unknown" },
    why: { known: "Known cookie from {o}.", db: "The name matches a cookie from {o}.", trackerDomain: "Comes from {o}, which makes its living from ads or tracking.", thirdParty: "Set by someone other than the site you visited.", long: "Lives for more than a year.", id: "Looks like a unique number.",
      csrf: "The name looks like one that protects forms.", loginName: "The name looks like a login. That is a guess.", prefix: "Set with extra protection.", none: "We do not know what it does. Unknown is not the same as dangerous." }
  }
};
const LANG = (navigator.language || "en").toLowerCase().startsWith("da") ? "da" : "en";
const T = TEXT[LANG];
const say = (s, v = {}) => s.replace(/\{(\w+)\}/g, (m, k) => (k in v ? String(v[k]) : m));
