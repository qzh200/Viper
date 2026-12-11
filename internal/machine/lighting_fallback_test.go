package machine

import (
	"strings"
	"testing"

	"viper/internal/agentservice"
	"viper/internal/domain"
)

// unavailableDevices makes the service answer GET_CONNECTED_DEVICE the way some
// service builds do: a failure with no data, while LIGHTING keeps working.
func unavailableDevices(service *fakeService) {
	service.devices = agentservice.Answer{Data: []byte("[]"), Result: agentservice.ResultFailed}
}

func TestLightingFallsBackToItsDataWhenTheDeviceListIsUnavailable(t *testing.T) {
	service := newFakeService()
	unavailableDevices(service)
	service.answers[agentservice.FunctionLighting] = answer(map[string]any{
		"brightness": 4,
		"color":      "#123456",
		"effect":     "WAVE",
		"speed":      3,
		"direction":  1,
	}, agentservice.ResultOK)

	backend := newBackend(t, service)

	lighting, err := backend.Lighting()
	if err != nil {
		t.Fatalf("设备列表读不到时不该让灯效一起失败: %v", err)
	}
	if lighting.Brightness != 4 {
		t.Errorf("亮度是 %d，不是灯效数据里的 4", lighting.Brightness)
	}
	if lighting.Effect != domain.EffectWave {
		t.Errorf("灯效是 %v，不是灯效数据里的波形", lighting.Effect)
	}
	if lighting.Speed != 3 || lighting.Direction != 1 {
		t.Errorf("速度/方向是 %d/%d，不是灯效数据里的 3/1", lighting.Speed, lighting.Direction)
	}
	if lighting.Zones[0] != (domain.RGBColor{R: 0x12, G: 0x34, B: 0x56}) {
		t.Errorf("第一个分区的颜色是 %#v，不是灯效数据里的 #123456", lighting.Zones[0])
	}
	if lighting.PerZone {
		t.Error("设备列表读不到时该按整体灯效上报")
	}
}

func TestLightingIsVerifiedThroughItsDataWhenTheDeviceListIsUnavailable(t *testing.T) {
	fastVerify(t)
	service := newFakeService()
	unavailableDevices(service)

	backend := newBackend(t, service)

	if err := backend.SetLighting(domain.RGBConfig{
		Effect:     domain.EffectMeteor,
		Speed:      5,
		Brightness: 4,
	}); err != nil {
		t.Fatalf("设置成功了却报失败: %v", err)
	}

	config := domain.RGBConfig{Brightness: 3, PerZone: true}
	config.Zones[0] = domain.RGBColor{R: 255}
	if err := backend.SetLighting(config); err != nil {
		t.Fatalf("分区灯效设置成功了却报失败: %v", err)
	}
}

func TestThatALightingThatWasNotAcceptedIsStillReportedWithoutTheDeviceList(t *testing.T) {
	fastVerify(t)
	service := newFakeService()
	unavailableDevices(service)
	service.answers[agentservice.FunctionLighting] = answer(map[string]any{
		"brightness": 3,
		"effect":     "BREATHING",
		"speed":      5,
		"direction":  0,
	}, agentservice.ResultOK)
	service.stale = map[string]bool{agentservice.FunctionLighting: true}

	backend := newBackend(t, service)

	err := backend.SetLighting(domain.RGBConfig{
		Effect:     domain.EffectMeteor,
		Speed:      5,
		Brightness: 4,
	})
	if err == nil {
		t.Fatal("机器没有接受这个亮度时该报错")
	}
	if !strings.Contains(err.Error(), "亮度") {
		t.Fatalf("错误里没有说清是亮度: %v", err)
	}
}

func TestBacklightFallsBackToItsDataWhenTheDeviceListIsUnavailable(t *testing.T) {
	service := newFakeService()
	unavailableDevices(service)
	service.answers[agentservice.FunctionLighting] = answer(map[string]any{
		"brightness": 2,
	}, agentservice.ResultOK)
	service.answers[agentservice.FunctionBacklightTimeout] = answer(
		map[string]any{"status": 1}, agentservice.ResultOK)

	backend := newBackend(t, service)

	backlight, err := backend.Backlight()
	if err != nil {
		t.Fatalf("设备列表读不到时不该让背光一起失败: %v", err)
	}
	if backlight.Brightness != 2 || !backlight.Timeout {
		t.Errorf("背光是 %#v，不是灯效数据里的亮度 2 和超时开着", backlight)
	}
}
