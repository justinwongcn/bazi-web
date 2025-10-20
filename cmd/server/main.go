package main

import (
    "errors"
    "html/template"
    "log"
    "net/http"
    "os"
    "path/filepath"
    "strconv"
    "time"

    "github.com/6tail/tyme4go/tyme"
)

type Result struct {
    Input struct {
        Year   int
        Month  int
        Day    int
        Hour   int
        Minute int
        TZ     string
    }

    SolarTimeStr string
    LunarDayStr  string
    EightCharStr string

    YearPillar string
    MonthPillar string
    DayPillar string
    HourPillar string

    YearStem  string
    YearBranch string
    MonthStem string
    MonthBranch string
    DayStem string
    DayBranch string
    HourStem string
    HourBranch string

    FetalOrigin string
    FetalBreath string
    OwnSign     string
    BodySign    string
    Sound       string

    Constellation string

    Error string
}

func main() {
    mux := http.NewServeMux()

    // Static files
    mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

    // Routes
    mux.HandleFunc("/", handleIndex)
    mux.HandleFunc("/bazi", handleCalc)

    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }
    log.Printf("Listening on :%s", port)
    if err := http.ListenAndServe(":"+port, mux); err != nil {
        log.Fatal(err)
    }
}

func parseInt(r *http.Request, name string, def int) (int, error) {
    val := r.FormValue(name)
    if val == "" {
        return def, nil
    }
    i, err := strconv.Atoi(val)
    if err != nil {
        return 0, err
    }
    return i, nil
}

func mustTemplates() *template.Template {
    pattern := filepath.Join("templates", "*.html")
    t, err := template.ParseGlob(pattern)
    if err != nil {
        log.Fatal("parse templates:", err)
    }
    return t
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
    t := mustTemplates()
    rd := Result{}
    // Default to now in Asia/Shanghai
    loc, _ := time.LoadLocation("Asia/Shanghai")
    now := time.Now().In(loc)
    rd.Input.Year = now.Year()
    rd.Input.Month = int(now.Month())
    rd.Input.Day = now.Day()
    rd.Input.Hour = now.Hour()
    rd.Input.Minute = now.Minute()
    rd.Input.TZ = "Asia/Shanghai"

    _ = t.ExecuteTemplate(w, "index.html", rd)
}

func handleCalc(w http.ResponseWriter, r *http.Request) {
    if err := r.ParseForm(); err != nil {
        http.Error(w, "Invalid form", http.StatusBadRequest)
        return
    }

    year, err := parseInt(r, "year", 0)
    if err != nil || year <= 0 {
        renderError(w, "年份不合法")
        return
    }
    month, err := parseInt(r, "month", 0)
    if err != nil || month < 1 || month > 12 {
        renderError(w, "月份不合法")
        return
    }
    day, err := parseInt(r, "day", 0)
    if err != nil || day < 1 || day > 31 {
        renderError(w, "日期不合法")
        return
    }
    hour, err := parseInt(r, "hour", 0)
    if err != nil || hour < 0 || hour > 23 {
        renderError(w, "小时不合法")
        return
    }
    minute, err := parseInt(r, "minute", 0)
    if err != nil || minute < 0 || minute > 59 {
        renderError(w, "分钟不合法")
        return
    }
    tz := r.FormValue("tz")
    if tz == "" {
        tz = "Asia/Shanghai"
    }
    loc, err := time.LoadLocation(tz)
    if err != nil {
        loc = time.FixedZone("CST", 8*3600)
    }

    // Build solar time according to specified timezone and convert to local wall time components
    // tyme4go uses YMDHMS without timezone; we pass the local time components as-is.
    // The user-provided fields are assumed to be in the chosen timezone.
    _ = time.Date(year, time.Month(month), day, hour, minute, 0, 0, loc) // ensure date is valid

    res := Result{}
    res.Input.Year = year
    res.Input.Month = month
    res.Input.Day = day
    res.Input.Hour = hour
    res.Input.Minute = minute
    res.Input.TZ = tz

    solarTime, terr := tyme.SolarTime{}.FromYmdHms(year, month, day, hour, minute, 0)
    if terr != nil {
        renderError(w, "无法解析公历时间")
        return
    }
    res.SolarTimeStr = solarTime.String()

    // Lunar date
    solarDay, _ := tyme.SolarDay{}.FromYmd(year, month, day)
    lunarDay := solarDay.GetLunarDay()
    res.LunarDayStr = lunarDay.String()

    lunarHour := solarTime.GetLunarHour()
    eachChar := lunarHour.GetEightChar()
    res.EightCharStr = eachChar.String()

    // Pillars and stems/branches
    y := eachChar.GetYear()
    m := eachChar.GetMonth()
    d := eachChar.GetDay()
    h := eachChar.GetHour()
    res.YearPillar = y.String()
    res.MonthPillar = m.String()
    res.DayPillar = d.String()
    res.HourPillar = h.String()
    res.YearStem = y.GetHeavenStem().String()
    res.YearBranch = y.GetEarthBranch().String()
    res.MonthStem = m.GetHeavenStem().String()
    res.MonthBranch = m.GetEarthBranch().String()
    res.DayStem = d.GetHeavenStem().String()
    res.DayBranch = d.GetEarthBranch().String()
    res.HourStem = h.GetHeavenStem().String()
    res.HourBranch = h.GetEarthBranch().String()

    // Extra info
    fetalOrigin := eachChar.GetFetalOrigin()
    res.FetalOrigin = fetalOrigin.String()
    res.Sound = fetalOrigin.GetSound().String()
    res.FetalBreath = eachChar.GetFetalBreath().String()
    res.OwnSign = eachChar.GetOwnSign().String()
    res.BodySign = eachChar.GetBodySign().String()

    res.Constellation = solarDay.GetConstellation().String()

    t := mustTemplates()
    if err := t.ExecuteTemplate(w, "result.html", res); err != nil {
        // fallback to index with error
        renderError(w, "渲染模板失败")
        return
    }
}

func renderError(w http.ResponseWriter, msg string) {
    t := mustTemplates()
    rd := Result{Error: msg}
    _ = t.ExecuteTemplate(w, "index.html", rd)
}

// Optional: basic sanity check of date
func validateDate(y, m, d int) error {
    if m < 1 || m > 12 {
        return errors.New("invalid month")
    }
    if d < 1 || d > 31 {
        return errors.New("invalid day")
    }
    return nil
}
