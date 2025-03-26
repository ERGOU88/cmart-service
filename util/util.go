package util

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"math/rand"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	jsoniter "github.com/json-iterator/go"
	"github.com/rs/xid"
	"github.com/shopspring/decimal"
	"github.com/zheng-ji/goSnowFlake"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/net/html"
)

var (
	iw *goSnowFlake.IdWorker
)

var JsonFast = jsoniter.ConfigCompatibleWithStandardLibrary

// InitSnowId 初始化iw
func InitSnowId() {
	var err error
	iw, err = goSnowFlake.NewIdWorker(1)
	if err != nil {
		log.Printf("init iw err:%s", err.Error())
		return
	}
}

// GetSnowId 获得一个唯一id
func GetSnowId() int64 {
	id, _ := iw.NextId()
	return id
}

// NewOrderId 年+月+日+时间+8位随机 16位
func NewOrderId() string {
	//t := time.Now().Format("060102150405")
	//return fmt.Sprintf("%s%d", t, GetSnowId())
	t := time.Now().Format("060102150405")
	return fmt.Sprintf("%s%d", t, GetXID())
}

// 商城订单 18位
func NewShopOrderId() string {
	t := time.Now().Format("20060102150405")
	return fmt.Sprintf("%s%d", t, GenerateRandnum(1000, 9999))
}

func GenerateRandnum(min, max int) int {
	rand.Seed(time.Now().UnixNano())
	num := rand.Intn(max - min)
	num = num + min
	return num
}

func GetTransactionId() string {
	return fmt.Sprintf("%s%d", "FPV", GetSnowId())
}

func GetXID() int64 {
	xidService := xid.New()
	return int64(xidService.Counter())
}

func GenSandeOrderNo() string {
	return fmt.Sprintf("%s%s", "sand", NewOrderId())
}

func GenWalletOrderNo(identifier string) string {
	return fmt.Sprintf("%s%s", identifier, NewOrderId())
}

func GenProxyShareCode() string {
	xidService := xid.New()
	return fmt.Sprintf("%s%d", "anm", xidService.Counter())
}

func GetXIDStr() string {
	xidService := xid.New()
	return xidService.String()
}

func MD5(str string) string {
	md := md5.New()
	md.Write([]byte(str))
	return fmt.Sprintf("%x", md.Sum(nil))
}

func Md5String(s string) (md5_str string) {
	md5_str = fmt.Sprintf("%x", md5.Sum([]byte(s)))
	return
}

func Contains(str string, s []string) bool {
	for _, v := range s {
		if strings.Contains(str, v) {
			return true
		}
	}
	return false
}

func PageInfo(page, size string) (p, s int) {
	p, _ = strconv.Atoi(page)
	s, _ = strconv.Atoi(size)

	if p <= 0 {
		p = 1
	}

	if s <= 0 || s > 300 {
		s = 10
	}

	return
}

func GetStrLen(r []rune) int {
	if len(r) == 0 {
		return 0
	}

	var letterlen, wordlen int
	for _, v := range r {
		// 是否为汉字
		if unicode.Is(unicode.Han, v) {
			wordlen++
			continue
		}

		letterlen++
	}

	length := letterlen + wordlen
	return length
}

func TrimHtml(src string) string {
	// 将HTML标签全转换成小写
	re, _ := regexp.Compile("\\<[\\S\\s]+?\\>")
	src = re.ReplaceAllStringFunc(src, strings.ToLower)

	// 去除STYLE
	re, _ = regexp.Compile("\\<style[\\S\\s]+?\\</style\\>")
	src = re.ReplaceAllString(src, "")

	// 去除SCRIPT
	re, _ = regexp.Compile("\\<script[\\S\\s]+?\\</script\\>")
	src = re.ReplaceAllString(src, "")

	// 去除所有尖括号内的HTML代码，并换成换行符
	re, _ = regexp.Compile("\\<[\\S\\s]+?\\>")
	src = re.ReplaceAllString(src, "\n")

	// 去除连续的换行符
	re, _ = regexp.Compile("\\s{2,}")
	src = re.ReplaceAllString(src, "\n")

	src = strings.Replace(src, "\n", "", -1)
	return strings.TrimSpace(src)
}

// 转化为中文展示 小于100不展示
func TransferChinese(num int) string {
	count := num / 100
	if count <= 0 {
		return "0"
	}

	chineseMap := []string{"00", "千", "万", "0万", "00万", "000万", "亿", "0亿", "00亿", "000亿"}
	chinese := fmt.Sprintf("%d%s", count/int(Pow(float64(10), len(fmt.Sprint(count))-1)), chineseMap[len(fmt.Sprint(count))-1])

	return chinese
}

func Pow(x float64, n int) float64 {
	if x == 0 {
		return 0
	}
	result := calPow(x, n)
	if n < 0 {
		result = 1 / result
	}
	return result
}

func calPow(x float64, n int) float64 {
	if n == 0 {
		return 1
	}
	if n == 1 {
		return x
	}

	// 向右移动一位
	result := calPow(x, n>>1)
	result *= result

	// 如果n是奇数
	if n&1 == 1 {
		result *= x
	}

	return result
}

// 检查map里面是否存在某个key，返回bool
func MapExist(m map[string]interface{}, key string) bool {
	if _, ok := m[key]; ok {
		return true
	}

	return false
}

func MapExistBySlice(m map[string]interface{}, keys []string) bool {
	for _, key := range keys {
		if _, ok := m[key]; !ok {
			return false
		}
	}

	return true
}

// 解析json字符串成 map
func JsonStringToMap(jsonStr string) (m map[string]interface{}, err error) {
	mp := map[string]interface{}{}
	if err := JsonFast.Unmarshal([]byte(jsonStr), &mp); err != nil {
		return nil, err
	}

	return mp, nil
}

type DateInfo struct {
	Date   string `json:"date"`
	Week   int    `json:"week"`
	Id     int    `json:"id"`
	WeekCn string `json:"week_cn"`
}

// GetBetweenDates 根据开始日期和结束日期计算出时间段内所有日期
// 参数为日期格式，如：2020-01-01
func GetBetweenDates(start, end string) ([]DateInfo, []string) {
	var list []DateInfo
	var weekDate []string
	timeFormatTpl := "2006-01-02 15:04:05"
	if len(timeFormatTpl) != len(start) {
		timeFormatTpl = timeFormatTpl[0:len(start)]
	}

	loc, _ := time.LoadLocation("Asia/Shanghai") //设置时区
	date, err := time.ParseInLocation(timeFormatTpl, start, loc)
	if err != nil {
		// 时间解析，异常
		return list, []string{}
	}

	date2, err := time.Parse(timeFormatTpl, end)
	if err != nil {
		// 时间解析，异常
		return list, []string{}
	}
	if date2.Before(date) {
		// 如果结束时间小于开始时间，异常
		return list, []string{}
	}

	var id int = 1
	// 输出日期格式固定
	timeFormatTpl = "2006-01-02"
	date2Str := date2.Format(timeFormatTpl)
	info := DateInfo{}
	info.Date = date.Format("01-02")
	info.Week = int(date.Weekday())
	info.WeekCn = GetWeekCn(info.Week)
	info.Id = id
	list = append(list, info)
	weekDate = append(weekDate, date.Format("2006-01-02"))

	for {
		id++
		info := DateInfo{}
		date = date.AddDate(0, 0, 1)
		dateStr := date.Format(timeFormatTpl)
		info.Date = date.Format("01-02")
		info.Week = int(date.Weekday())
		info.WeekCn = GetWeekCn(info.Week)
		info.Id = id
		list = append(list, info)
		weekDate = append(weekDate, date.Format("2006-01-02"))
		if dateStr == date2Str {
			break
		}
	}

	return list, weekDate
}

// 获取周几（中文）
func GetWeekCn(week int) string {
	switch week {
	case 0:
		return "周日"
	case 1:
		return "周一"
	case 2:
		return "周二"
	case 3:
		return "周三"
	case 4:
		return "周四"
	case 5:
		return "周五"
	case 6:
		return "周六"
	}

	return ""
}

// 数字是否相邻（允许乱序）
func IsContinuous(slice []int64, n int) (bool, int64, int64) {
	if len(slice) == 0 || n == 0 {
		return false, 0, 0
	}

	max := slice[0]
	min := slice[0]

	for i := 1; i < n; i++ {
		if slice[i] == 0 {
			return false, 0, 0
		}

		if min > slice[i] {
			min = slice[i]
		}

		if max < slice[i] {
			max = slice[i]
		}

	}

	if max-min > int64(n)-1 {
		return false, min, max
	}

	return true, min, max
}

// 隐藏手机号码（4位）
func HideMobileNum(mobileNum string) string {
	slice := strings.Split(mobileNum, "")
	if len(slice) != 11 {
		return mobileNum
	}

	return strings.Join(slice[0:3], "") + "****" + strings.Join(slice[7:], "")
}

// 隐藏区块链地址（展示前4位）
func HideUserAddr(addr string) string {
	if addr == "" {
		return ""
	}

	slice := strings.Split(addr, "")
	return strings.Join(slice[0:4], "") + "**********"
}

// 隐藏真实姓名
func HideRealName(name string) (result string) {
	if name == "" {
		return ""
	}

	nameRune := []rune(name)
	lens := len(nameRune)
	if lens <= 1 {
		result = "***"
		return
	}
	if lens == 2 {
		result = string(nameRune[:1]) + "*"
		return
	}

	if lens == 3 {
		result = string(nameRune[:1]) + "*" + string(nameRune[2:3])
		return
	}

	if lens == 4 {
		result = string(nameRune[:1]) + "**" + string(nameRune[lens-1:lens])
		return
	}

	if lens > 4 {
		result = string(nameRune[:2]) + "***" + string(nameRune[lens-2:lens])
	}

	return
}

// 隐藏身份证
func HideIdCard(idCard string) string {
	if idCard == "" {
		return ""
	}

	cardRune := []rune(idCard)
	lens := len(cardRune)
	return string(cardRune[:3]) + "***" + string(cardRune[lens-4:lens])
}

// 银行卡后四位
func HideBankCard(bankCard string) string {
	if bankCard == "" {
		return ""
	}

	cardRune := []rune(bankCard)
	lens := len(cardRune)
	return string(cardRune[lens-4 : lens])
}

// 判断字符串是否都为空格
func IsSpace(r []rune) bool {
	if len(r) == 0 {
		return false
	}

	for _, v := range r {
		if b := unicode.IsSpace(v); !b {
			return true
		}
	}

	return false
}

// 转换为时分秒
func ResolveTime(seconds int) string {
	oneMin := 60
	oneHour := 60 * oneMin
	oneDay := 24 * oneHour

	var day = seconds / oneDay
	hour := (seconds - day*oneDay) / oneHour
	minute := (seconds - day*oneDay - hour*oneHour) / oneMin
	second := seconds - day*oneDay - hour*oneHour - minute*oneMin

	var res string
	if hour > 0 {
		res = fmt.Sprintf("%dh", hour)
	}

	if minute > 0 {
		res += fmt.Sprintf("%dm", minute)
	}

	if second > 0 {
		res += fmt.Sprintf("%ds", second)
	}

	return res
}

func FormatDuration(duration time.Time) string {
	hours := time.Now().Sub(duration).Hours()
	if hours > 24*365 {
		return duration.Format("2006-01-02")
	}

	if hours > 24 {
		return duration.Format("01-02 ")
	}

	if hours > 1 {
		return fmt.Sprintf("%d小时前", int(math.Ceil(hours)))
	}

	minute := time.Now().Sub(duration).Minutes()
	return fmt.Sprintf("%d分钟之前", int(math.Ceil(minute)))
}

// map to struct
func ToStruct(m map[string]interface{}, u interface{}) error {
	v := reflect.ValueOf(u)
	if v.Kind() != reflect.Ptr {
		return errors.New("must ptr")
	}

	v = v.Elem()
	if v.Kind() != reflect.Struct {
		return errors.New("must struct")
	}

	findFromMap := func(key string, nameTag string) interface{} {
		for k, v := range m {
			if k == key || k == nameTag {
				return v
			}
		}

		return nil
	}

	for i := 0; i < v.NumField(); i++ {
		val := findFromMap(v.Type().Field(i).Name, v.Type().Field(i).Tag.Get("name"))
		if val != nil && reflect.ValueOf(val).Kind() == v.Field(i).Kind() {
			v.Field(i).Set(reflect.ValueOf(val))
		}
	}

	return nil
}

func GetHtmlNode(content string) (*html.Node, error) {
	doc, err := html.Parse(strings.NewReader(content))
	if err != nil {
		return nil, err
	}

	var b *html.Node
	var f func(*html.Node)
	f = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "body" {
			b = n
		}

		for c := n.FirstChild; c != nil; c = c.NextSibling {
			f(c)
		}
	}

	f(doc)
	if b != nil {
		return b, nil
	}

	return nil, errors.New("Missing <body> in the node tree")
}

func RenderNode(n *html.Node) string {
	var buf bytes.Buffer
	w := io.Writer(&buf)
	html.Render(w, n)
	return buf.String()
}

// prec 代表小数位数
func TruncFloat(f float64, prec int) float64 {
	x := math.Pow10(prec)
	return math.Trunc(f*x) / x
}

var base = []byte("0123456789")

// 6位数字
func GenQrcodeInfo() string {
	rand.Seed(time.Now().Unix())
	id := make([]byte, 6)
	for i := 0; i < 6; i++ {
		id[i] = base[rand.Int()%len(base)]
	}

	return string(id)
}

func GenPassword(pwd string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(pwd), bcrypt.DefaultCost)
	if err != nil {
		fmt.Println(err)
		return "", err
	}

	return string(hash), nil
}

func Decimal(value float64) float64 {
	value, _ = strconv.ParseFloat(fmt.Sprintf("%.2f", value), 64)
	return value
}

// Sha256 计算hash
func Sha256(str string) (string, error) {
	h := sha256.New()
	_, err := h.Write([]byte(str))
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// UniqueStringArr 字符串数组去重
func UniqueStringArr(arr []string) []string {
	uniqueMap := make(map[string]struct{})
	for _, str := range arr {
		uniqueMap[str] = struct{}{}
	}

	uniqueArr := []string{}
	for str := range uniqueMap {
		uniqueArr = append(uniqueArr, str)
	}
	return uniqueArr
}

// Round1 returns the rounded value of x to specified precision, use ROUND_HALF_UP mode.
// For example:
//
//		  Round1(0.6635, 3)   // 0.664
//	   Round1(0.363636, 2) // 0.36
//	   Round1(0.363636, 1) // 0.4
func RoundWithPrecision(x float64, precision int) float64 {
	if precision == 0 {
		return math.Round(x)
	}

	p := math.Pow10(precision)
	if precision < 0 {
		return math.Round(x*p) * math.Pow10(-precision)
	}

	return math.Round(x*p) / p
}

func NewRoundWithPrecision(x float64, precision int32) float64 {
	if x == 0 {
		return 0
	}

	if precision <= 0 {
		return 0
	}

	res, _ := decimal.NewFromFloat(x).Round(precision).Float64()
	return res
}
