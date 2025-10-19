package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"redis-service/internal/config"
	"redis-service/internal/kafkax" // 추가
	"redis-service/internal/model"
	"redis-service/internal/repository"
	"redis-service/internal/store"

	jsoniter "github.com/json-iterator/go"
)

type SessionService struct {
	repo  store.Repository
	store repository.Session
}

// 외부에서 설정 가능한 카프카 퍼블리셔 (기본 Noop)
var gwPublisher kafkax.Publisher = kafkax.Noop()

// 애플리케이션 초기화 시 호출하여 퍼블리셔 주입
func SetPublisher(p kafkax.Publisher) {
	if p != nil {
		gwPublisher = p
	}
}

func NewSessionService(repo store.Repository, st repository.Session) *SessionService {
	return &SessionService{repo: repo, store: st}
}

// kafka
type gwLog struct {
	Ts           string `json:"timeStamp"`
	Tcid         string `json:"tcId"`
	TcidSrno     string `json:"tcIdSrno"`
	TcidCreMabd  string `json:"tcIdCreMabd"`
	BizSrvcCd    string `json:"bizSrvcCd"`
	BizSrvcIp    string `json:"bizSrvcIp"`
	RasTyp       string `json:"rasTyp"`
	NmlYn        string `json:"nmlYn"`
	ApiPath      string `json:"apiPath"`
	CmnSrvcCd    string `json:"cmnSrvcCd"`
	CmnBizSrvcCd string `json:"cmnBizSrvcCd"`
	ApiGroupCd   string `json:"apiGroupCd"`
	ApiCd        string `json:"apiCd"`
	Guid         string `json:"guid"`
	InterId      string `json:"interId"`
	MessageCd    string `json:"messageCd"`
	HostName     string `json:"hostName"`
	Body         string `json:"data,omitempty"`

	GroupCode string `json:"group_code,omitempty"`
	ApiCode   string `json:"api_code,omitempty"`
}

func (s *SessionService) SetSession(ctx context.Context, data model.SessionData) error {

	// key 검증
	if strings.TrimSpace(data.Key) == "" {
		return errors.New("missing session key or prefix")
	}

	// DB 검증
	ok, err := s.repo.ExistKey(ctx, data.Prefix, data.Key)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("invalid session key")
	}

	// 프리픽스 적용
	data.Key = s.ApplyPrefix(data.Prefix, data.Key)

	// TTL 검증 및 기본값
	var ttl time.Duration

	if data.TTLSeconds < 0 {
		data.TTLSeconds = 0
	} else if data.TTLSeconds == 0 {
		data.TTLSeconds = int(config.AppConfig.Redis.DefaultTTLSeconds)
	}

	ttl = time.Duration(data.TTLSeconds) * time.Second

	// JSON으로 직렬화해서 저장 (value가 어떤 타입이든!)
	value, err := jsoniter.Marshal(data.Value)
	if err != nil {
		// 로그
		return err
	}

	return s.store.SetSession(ctx, data.Key, value, ttl)
}

func (s *SessionService) CreateSession(ctx context.Context, data model.SessionData) error {

	// key 검증
	if strings.TrimSpace(data.Key) == "" {
		return errors.New("missing session key or prefix")
	}
	// DB 검증
	ok, err := s.repo.ExistKey(ctx, data.Prefix, data.Key)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("invalid session key")
	}

	// 프리픽스 적용
	data.Key = s.ApplyPrefix(data.Prefix, data.Key)

	// TTL 검증 및 기본값
	var ttl time.Duration

	if data.TTLSeconds < 0 {
		data.TTLSeconds = 0
	} else if data.TTLSeconds == 0 {
		data.TTLSeconds = int(config.AppConfig.Redis.DefaultTTLSeconds)
	}

	ttl = time.Duration(data.TTLSeconds) * time.Second

	// value type 체크

	// JSON으로 직렬화해서 저장 (value가 어떤 타입이든!)
	value, err := jsoniter.Marshal(data.Value)
	if err != nil {
		// 로그
		return err
	}

	return s.store.CreateSession(ctx, data.Key, value, ttl)
}

func (s *SessionService) UpdateSession(ctx context.Context, data model.SessionData) error {
	// key 검증
	if strings.TrimSpace(data.Key) == "" {
		return errors.New("missing session key or prefix")
	}

	// 프리픽스 적용
	data.Key = s.ApplyPrefix(data.Prefix, data.Key)

	// TTL 검증 및 기본값
	var ttl time.Duration

	if data.TTLSeconds < 0 {
		data.TTLSeconds = 0
	} else if data.TTLSeconds == 0 {
		data.TTLSeconds = int(config.AppConfig.Redis.DefaultTTLSeconds)
	}

	ttl = time.Duration(data.TTLSeconds) * time.Second

	// value type 체크

	// JSON으로 직렬화해서 저장 (value가 어떤 타입이든!)
	value, err := jsoniter.Marshal(data.Value)
	if err != nil {
		// 로그
		return err
	}

	return s.store.UpdateSession(ctx, data.Key, value, ttl)
}

func (s *SessionService) GetSession(ctx context.Context, key string) (interface{}, int, error) {
	// key 검증
	if key == "" {
		return nil, 0, errors.New("need to session key")
	}

	// 값 검증
	val, ttl, err := s.store.GetSession(ctx, key)

	if err != nil {
		return nil, 0, err
	}
	if val == "" {
		return nil, 0, errors.New("session value is empty") // cache miss
	}
	// 값이 JSON으로 저장되어 있으므로, interface{}로 언마샬
	var result interface{}
	if err := jsoniter.Unmarshal([]byte(val), &result); err != nil {
		return nil, 0, errors.New("JSON unmarshal error : " + err.Error())
	}

	// 시간 변환 why?
	var ttlSec int
	switch {
	case ttl <= 0:
		ttlSec = 0 // 무제한 또는 key 없음 → 0으로 처리
	default:
		ttlSec = int(ttl.Seconds())
	}

	return result, ttlSec, err
}

func (s *SessionService) DeleteSession(ctx context.Context, data model.SessionData) error {
	// key 검증
	if strings.TrimSpace(data.Key) == "" {
		return errors.New("missing session key or prefix")
	}

	// 프리픽스 적용
	data.Key = s.ApplyPrefix(data.Prefix, data.Key)

	return s.store.DeleteSession(ctx, data.Key)
}

// ✅ 타겟 Redis에 저장
func (s *SessionService) SetSessionWithTarget(ctx context.Context, data model.SessionData) error {

	// key 검증
	if strings.TrimSpace(data.Key) == "" {
		return errors.New("missing session key or prefix")
	}

	// DB 검증
	ok, err := s.repo.ExistKey(ctx, data.Prefix, data.Key)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("invalid session key")
	}

	// 프리픽스 적용
	data.Key = s.ApplyPrefix(data.Prefix, data.Key)

	// TTL 검증 및 기본값
	var ttl time.Duration

	if data.TTLSeconds < 0 {
		data.TTLSeconds = 0
	} else if data.TTLSeconds == 0 {
		data.TTLSeconds = int(config.AppConfig.Redis.DefaultTTLSeconds)
	}

	ttl = time.Duration(data.TTLSeconds) * time.Second

	// value type 체크

	// JSON으로 직렬화해서 저장 (value가 어떤 타입이든!)
	value, err := jsoniter.Marshal(data.Value)
	if err != nil {
		// 로그
		return err
	}

	if storeWithTarget, ok := s.store.(interface {
		SetSessionWithTarget(context.Context, string, string, string, string, []byte, time.Duration) error
	}); ok {
		return storeWithTarget.SetSessionWithTarget(ctx, data.Host, data.Username, data.Password, data.Key, value, ttl)
	}
	return ErrUnsupportedTarget
}

// ✅ 타겟 Redis에서 조회
func (s *SessionService) GetSessionWithTarget(ctx context.Context, data model.SessionData) (interface{}, int, error) {

	// key 검증
	if strings.TrimSpace(data.Key) == "" {
		return nil, 0, errors.New("missing session key or prefix")
	}

	// 프리픽스 적용
	data.Key = s.ApplyPrefix(data.Prefix, data.Key)

	if storeWithTarget, ok := s.store.(interface {
		GetSessionWithTarget(context.Context, string, string, string, string) (string, time.Duration, error)
	}); ok {

		val, ttl, err := storeWithTarget.GetSessionWithTarget(ctx, data.Host, data.Username, data.Password, data.Key)

		if err != nil {
			return nil, 0, err
		}
		if val == "" {
			return nil, 0, errors.New("session value is empty") // cache miss
		}
		// 값이 JSON으로 저장되어 있으므로, interface{}로 언마샬
		var result interface{}
		if err := jsoniter.Unmarshal([]byte(val), &result); err != nil {
			return nil, 0, errors.New("JSON unmarshal error : " + err.Error())
		}

		// 시간 변환 why?
		var ttlSec int
		switch {
		case ttl <= 0:
			ttlSec = 0 // 무제한 또는 key 없음 → 0으로 처리
		default:
			ttlSec = int(ttl.Seconds())
		}

		return result, ttlSec, nil
	}
	return "", 0, ErrUnsupportedTarget
}

// 사용자 정의 에러
var ErrUnsupportedTarget = fmt.Errorf("store does not support target-based Redis access")

func (s *SessionService) SaveSession(ctx context.Context, data model.SessionData) error {
	// key 검증
	if strings.TrimSpace(data.Key) == "" {
		return errors.New("missing session key or prefix")
	}

	// 프리픽스 적용
	data.Key = s.ApplyPrefix(data.Prefix, data.Key)

	// TTL 검증 및 기본값
	var ttl time.Duration

	if data.TTLSeconds < 0 {
		data.TTLSeconds = 0
	} else if data.TTLSeconds == 0 {
		data.TTLSeconds = int(config.AppConfig.Redis.DefaultTTLSeconds)
	}

	ttl = time.Duration(data.TTLSeconds) * time.Second

	// ctx context.Context, key string, value map[string]interface{}, ttl time.Duration) error
	return s.store.SaveSession(ctx, data.Key, data.Value, ttl)

}

func (s *SessionService) FindFieldSession(ctx context.Context, data model.SessionData) (interface{}, error) {
	// key 검증
	if strings.TrimSpace(data.Key) == "" {
		return nil, errors.New("missing session key or prefix")
	}

	// 프리픽스 적용
	data.Key = s.ApplyPrefix(data.Prefix, data.Key)

	// 저장소에서 필드 조회 (RedisJSON JSON.GET과 유사)
	val, err := s.store.LoadSessionField(ctx, data.Key, data.Field)

	if err != nil {
		// 예: if errors.Is(err, redis.Nil) { return nil, nil } // miss는 nil 반환 정책 등
		return nil, err
	}
	if val == "" {
		return nil, errors.New("session value is empty") // cache miss
	}

	// 값이 JSON으로 저장되어 있으므로, interface{}로 언마샬
	raw := strings.TrimSpace(val)
	// ⚠️ 여기서 '빈 문자열'은 실제 값일 수도 있음. miss와 혼동 금지.
	// miss는 위 err로 판정하고, 여긴 '진짜 빈 문자열 값'으로 취급
	if raw == "" {
		return "", nil
	}

	if json.Valid([]byte(val)) {
		var result interface{}
		if err := jsoniter.Unmarshal([]byte(val), &result); err != nil {
			return nil, errors.New("JSON unmarshal error : " + err.Error())
		}
		return result, nil

	}

	return val, err

}

// 요청 URL Path로 요청 정보를 조회
func (s *SessionService) FindRequestData(ctx context.Context, req model.RequestData, fwHeader string, body []byte) (model.RequestData, error) {

	// X-Fw-Header 설정이 없거나 기본값이 아니면 스킵
	if !strings.EqualFold(strings.TrimSpace(config.AppConfig.Application.HeaderName), "X-Fw-Header") {
		return req, nil
	}

	data, err := s.repo.FindRequestData(ctx, req)

	if ok, _ := s.repo.ExistConfig(ctx, config.AppConfig.Application.Log.Inbound.Request); ok {
		publishlog(req, FwHeaderToMap(fwHeader), body, "11")
	}

	return data, err
}

func publishlog(req model.RequestData, merged map[string]string, data []byte, rasTyp string) {

	merged["TCIDSRNO"] = bumpTCIDSRNO(merged["TCIDSRNO"])

	ev := gwLog{
		Ts:           strings.Replace(time.Now().Format("20060102150405.000"), ".", "", 1),
		Tcid:         merged["TCID"],
		TcidSrno:     merged["TCIDSRNO"],
		TcidCreMabd:  "00",
		BizSrvcCd:    merged["BizSrvcCd"],
		BizSrvcIp:    merged["BizSrvcIp"],
		RasTyp:       rasTyp, // 11 요청, 12 응답, 21 : 송신 22 수신
		NmlYn:        "N",
		ApiPath:      req.RequestURL, // r.URL.String() 사용 제거
		CmnSrvcCd:    req.ApiCode,
		CmnBizSrvcCd: req.ApiGroupCode,
		ApiGroupCd:   config.AppConfig.Application.GroupCode,
		ApiCd:        req.ApiCode,
		Guid:         "",
		InterId:      "",
		MessageCd:    "",
		HostName:     req.RequestHost,
		Body:         truncate(data, 4*1024), // 4KiB 제한
	}

	buf, _ := json.Marshal(ev)

	// Kafka 송신 (키: TCID 우선, 없으면 BizSrvcCd → ApiCd)
	key := ev.Tcid
	if key == "" {
		key = ev.BizSrvcCd
	}
	if key == "" {
		key = ev.ApiCd
	}
	gwPublisher.Publish([]byte(key), buf)
}

// X-Fw-Header 문자열 -> map[string]string
func FwHeaderToMap(fwHeader string) map[string]string {
	out := make(map[string]string)
	if strings.TrimSpace(fwHeader) == "" {
		return out
	}
	for _, tok := range splitFwHeaderTokens(fwHeader) {
		tok = strings.TrimSpace(tok)
		if tok == "" {
			continue
		}
		kv := strings.SplitN(tok, "=", 2)
		if len(kv) != 2 {
			continue
		}
		k := strings.TrimSpace(kv[0])
		v := strings.TrimSpace(kv[1])
		v = strings.Trim(v, `"`) // 양쪽 따옴표 제거
		if k == "" {
			continue
		}
		out[k] = v // 중복 키가 있으면 마지막 값이 승리
	}
	return out
}

// 구분자(;,)를 따옴표 내부는 보존하면서 토큰 분리
func splitFwHeaderTokens(s string) []string {
	var tokens []string
	var b strings.Builder
	inQuotes := false

	for _, r := range s {
		switch r {
		case '"':
			inQuotes = !inQuotes
			b.WriteRune(r)
		case ';', ',':
			if inQuotes {
				b.WriteRune(r)
			} else {
				tokens = append(tokens, b.String())
				b.Reset()
			}
		default:
			b.WriteRune(r)
		}
	}
	if b.Len() > 0 {
		tokens = append(tokens, b.String())
	}
	return tokens
}

// 응답 헤더 문자열에서 TCIDSRNO 값만 +1
func bumpTCIDSRNO(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return raw
	}
	// 숫자만 허용
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return raw
		}
	}

	// 자리수 유지하며 +1 (캐리 전파)
	b := []byte(s)
	carry := byte(1)
	for i := len(b) - 1; i >= 0 && carry == 1; i-- {
		d := b[i] - '0' + carry
		if d >= 10 {
			b[i] = '0'
			carry = 1
		} else {
			b[i] = '0' + d
			carry = 0
		}
	}
	if carry == 1 {
		// 오버플로우 시 앞에 1 추가 (예: "999" -> "1000")
		b = append([]byte{'1'}, b...)
	}
	return string(b)
}

func truncate(s []byte, n int) string {
	if len(s) <= n {
		return string(s)
	}
	return string(s[:n])
}

// 프리픽스 적용: prefix가 비어있으면 key 그대로 반환
func (s *SessionService) ApplyPrefix(prefix, key string) string {
	if strings.TrimSpace(prefix) == "" {
		return key
	}
	return prefix + ":" + key
}
