//go:build cgo

package realtime

/*
#include <aws_ivs_realtime.h>
#include <stdlib.h>
#include <stdint.h>

// Aliases carrying const in the type name. A Go signature cannot spell const,
// so the trampolines below name these instead, which is what makes the
// prototypes cgo generates for them match the SDK's callback types.
typedef aws_ivs_realtime_stage_stream* aws_ivs_realtime_stage_stream_ptr;
typedef const aws_ivs_realtime_error const_aws_ivs_realtime_error;
typedef const aws_ivs_realtime_participant_info const_aws_ivs_realtime_participant_info;
typedef const aws_ivs_realtime_stage_stream_ptr const_aws_ivs_realtime_stage_stream_ptr;
typedef const uint8_t const_uint8_t;

// The Go trampolines, declared so the shims below can call them.
extern void goCueSentCb(const_aws_ivs_realtime_error*, uintptr_t);
extern void goAudioCb(const_uint8_t*, size_t, size_t, size_t, size_t, uint32_t, int64_t, uintptr_t);
extern void goConnectionStateChangedCb(aws_ivs_realtime_connection_state, const_aws_ivs_realtime_error*, uintptr_t);
extern void goParticipantJoinedCb(const_aws_ivs_realtime_participant_info*, uintptr_t);
extern void goParticipantLeftCb(const_aws_ivs_realtime_participant_info*, uintptr_t);
extern void goParticipantMetadataUpdatedCb(const_aws_ivs_realtime_participant_info*, uintptr_t);
extern void goParticipantPublishStateChangedCb(const_aws_ivs_realtime_participant_info*, aws_ivs_realtime_publish_state, uintptr_t);
extern void goParticipantSubscribeStateChangedCb(const_aws_ivs_realtime_participant_info*, aws_ivs_realtime_subscribe_state, uintptr_t);
extern void goStreamsAddedCb(const_aws_ivs_realtime_participant_info*, const_aws_ivs_realtime_stage_stream_ptr*, size_t, uintptr_t);
extern void goStreamsRemovedCb(const_aws_ivs_realtime_participant_info*, const_aws_ivs_realtime_stage_stream_ptr*, size_t, uintptr_t);
extern void goStreamsMutedChangedCb(const_aws_ivs_realtime_participant_info*, const_aws_ivs_realtime_stage_stream_ptr*, size_t, uintptr_t);
extern void goErrorCb(const_aws_ivs_realtime_error*, uintptr_t);
extern aws_ivs_realtime_stream_type goSubscriptionTypesCb(const_aws_ivs_realtime_participant_info*, uintptr_t);
extern bool goShouldPublishCb(const_aws_ivs_realtime_participant_info*, uintptr_t);
extern void goStreamsToPublishCb(const_aws_ivs_realtime_participant_info*, aws_ivs_realtime_publish_streams*, uintptr_t);

// Each shim adapts a trampoline to the SDK's callback type, converting user_data
// from void* to uintptr_t. A Go func value is not a C function pointer.
static void cShimCueSentCb(const_aws_ivs_realtime_error* a0, void* a1) { goCueSentCb(a0, (uintptr_t)a1); }
static void cShimAudioCb(const_uint8_t* a0, size_t a1, size_t a2, size_t a3, size_t a4, uint32_t a5, int64_t a6, void* a7) { goAudioCb(a0, a1, a2, a3, a4, a5, a6, (uintptr_t)a7); }
static void cShimConnectionStateChangedCb(aws_ivs_realtime_connection_state a0, const_aws_ivs_realtime_error* a1, void* a2) { goConnectionStateChangedCb(a0, a1, (uintptr_t)a2); }
static void cShimParticipantJoinedCb(const_aws_ivs_realtime_participant_info* a0, void* a1) { goParticipantJoinedCb(a0, (uintptr_t)a1); }
static void cShimParticipantLeftCb(const_aws_ivs_realtime_participant_info* a0, void* a1) { goParticipantLeftCb(a0, (uintptr_t)a1); }
static void cShimParticipantMetadataUpdatedCb(const_aws_ivs_realtime_participant_info* a0, void* a1) { goParticipantMetadataUpdatedCb(a0, (uintptr_t)a1); }
static void cShimParticipantPublishStateChangedCb(const_aws_ivs_realtime_participant_info* a0, aws_ivs_realtime_publish_state a1, void* a2) { goParticipantPublishStateChangedCb(a0, a1, (uintptr_t)a2); }
static void cShimParticipantSubscribeStateChangedCb(const_aws_ivs_realtime_participant_info* a0, aws_ivs_realtime_subscribe_state a1, void* a2) { goParticipantSubscribeStateChangedCb(a0, a1, (uintptr_t)a2); }
static void cShimStreamsAddedCb(const_aws_ivs_realtime_participant_info* a0, const_aws_ivs_realtime_stage_stream_ptr* a1, size_t a2, void* a3) { goStreamsAddedCb(a0, a1, a2, (uintptr_t)a3); }
static void cShimStreamsRemovedCb(const_aws_ivs_realtime_participant_info* a0, const_aws_ivs_realtime_stage_stream_ptr* a1, size_t a2, void* a3) { goStreamsRemovedCb(a0, a1, a2, (uintptr_t)a3); }
static void cShimStreamsMutedChangedCb(const_aws_ivs_realtime_participant_info* a0, const_aws_ivs_realtime_stage_stream_ptr* a1, size_t a2, void* a3) { goStreamsMutedChangedCb(a0, a1, a2, (uintptr_t)a3); }
static void cShimErrorCb(const_aws_ivs_realtime_error* a0, void* a1) { goErrorCb(a0, (uintptr_t)a1); }
static aws_ivs_realtime_stream_type cShimSubscriptionTypesCb(const_aws_ivs_realtime_participant_info* a0, void* a1) { return goSubscriptionTypesCb(a0, (uintptr_t)a1); }
static bool cShimShouldPublishCb(const_aws_ivs_realtime_participant_info* a0, void* a1) { return goShouldPublishCb(a0, (uintptr_t)a1); }
static void cShimStreamsToPublishCb(const_aws_ivs_realtime_participant_info* a0, aws_ivs_realtime_publish_streams* a1, void* a2) { goStreamsToPublishCb(a0, a1, (uintptr_t)a2); }

// The address of each shim, as the SDK's callback type.
static inline aws_ivs_realtime_cue_sent_cb cGetCueSentCb(void) { return cShimCueSentCb; }
static inline aws_ivs_realtime_audio_cb cGetAudioCb(void) { return cShimAudioCb; }
static inline aws_ivs_realtime_connection_state_changed_cb cGetConnectionStateChangedCb(void) { return cShimConnectionStateChangedCb; }
static inline aws_ivs_realtime_participant_joined_cb cGetParticipantJoinedCb(void) { return cShimParticipantJoinedCb; }
static inline aws_ivs_realtime_participant_left_cb cGetParticipantLeftCb(void) { return cShimParticipantLeftCb; }
static inline aws_ivs_realtime_participant_metadata_updated_cb cGetParticipantMetadataUpdatedCb(void) { return cShimParticipantMetadataUpdatedCb; }
static inline aws_ivs_realtime_participant_publish_state_changed_cb cGetParticipantPublishStateChangedCb(void) { return cShimParticipantPublishStateChangedCb; }
static inline aws_ivs_realtime_participant_subscribe_state_changed_cb cGetParticipantSubscribeStateChangedCb(void) { return cShimParticipantSubscribeStateChangedCb; }
static inline aws_ivs_realtime_streams_added_cb cGetStreamsAddedCb(void) { return cShimStreamsAddedCb; }
static inline aws_ivs_realtime_streams_removed_cb cGetStreamsRemovedCb(void) { return cShimStreamsRemovedCb; }
static inline aws_ivs_realtime_streams_muted_changed_cb cGetStreamsMutedChangedCb(void) { return cShimStreamsMutedChangedCb; }
static inline aws_ivs_realtime_error_cb cGetErrorCb(void) { return cShimErrorCb; }
static inline aws_ivs_realtime_subscription_types_cb cGetSubscriptionTypesCb(void) { return cShimSubscriptionTypesCb; }
static inline aws_ivs_realtime_should_publish_cb cGetShouldPublishCb(void) { return cShimShouldPublishCb; }
static inline aws_ivs_realtime_streams_to_publish_cb cGetStreamsToPublishCb(void) { return cShimStreamsToPublishCb; }

// Wrappers for the functions that take user_data, which pass it as uintptr_t.
static inline bool cw_aws_ivs_realtime_local_subtitle_stream_send_cue(aws_ivs_realtime_local_subtitle_stream* local_subtitle_stream, const aws_ivs_realtime_subtitle_cue* cue, aws_ivs_realtime_cue_sent_cb callback, uintptr_t user_data, aws_ivs_realtime_error** out_error) {
    return aws_ivs_realtime_local_subtitle_stream_send_cue(local_subtitle_stream, cue, callback, (void*)user_data, out_error);
}
static inline bool cw_aws_ivs_realtime_stage_create(const char* token, aws_ivs_realtime_stage_strategy* stage_strategy, uintptr_t stage_event_callbacks, aws_ivs_realtime_stage** out_stage, aws_ivs_realtime_error** out_error) {
    aws_ivs_realtime_stage_event_callbacks stage_event_callbacks_table = {0};
    stage_event_callbacks_table.size = sizeof(aws_ivs_realtime_stage_event_callbacks);
    if (stage_event_callbacks != 0) {
        stage_event_callbacks_table.user_data = (void*)stage_event_callbacks;
        stage_event_callbacks_table.on_connection_state_changed = cGetConnectionStateChangedCb();
        stage_event_callbacks_table.on_participant_joined = cGetParticipantJoinedCb();
        stage_event_callbacks_table.on_participant_left = cGetParticipantLeftCb();
        stage_event_callbacks_table.on_participant_metadata_updated = cGetParticipantMetadataUpdatedCb();
        stage_event_callbacks_table.on_participant_publish_state_changed = cGetParticipantPublishStateChangedCb();
        stage_event_callbacks_table.on_participant_subscribe_state_changed = cGetParticipantSubscribeStateChangedCb();
        stage_event_callbacks_table.on_streams_added = cGetStreamsAddedCb();
        stage_event_callbacks_table.on_streams_removed = cGetStreamsRemovedCb();
        stage_event_callbacks_table.on_streams_muted_changed = cGetStreamsMutedChangedCb();
        stage_event_callbacks_table.on_error = cGetErrorCb();
    }
    return aws_ivs_realtime_stage_create(token, stage_strategy, &stage_event_callbacks_table, out_stage, out_error);
}
static inline bool cw_aws_ivs_realtime_stage_set_audio_callback(aws_ivs_realtime_stage* stage, aws_ivs_realtime_audio_cb callback, uintptr_t user_data, aws_ivs_realtime_error** out_error) {
    return aws_ivs_realtime_stage_set_audio_callback(stage, callback, (void*)user_data, out_error);
}
static inline bool cw_aws_ivs_realtime_stage_strategy_create(uintptr_t callbacks, aws_ivs_realtime_stage_strategy** out_stage_strategy, aws_ivs_realtime_error** out_error) {
    aws_ivs_realtime_stage_strategy_callbacks callbacks_table = {0};
    callbacks_table.size = sizeof(aws_ivs_realtime_stage_strategy_callbacks);
    if (callbacks != 0) {
        callbacks_table.user_data = (void*)callbacks;
        callbacks_table.subscription_types = cGetSubscriptionTypesCb();
        callbacks_table.should_publish = cGetShouldPublishCb();
        callbacks_table.streams_to_publish = cGetStreamsToPublishCb();
    }
    return aws_ivs_realtime_stage_strategy_create(&callbacks_table, out_stage_strategy, out_error);
}
static inline bool cw_aws_ivs_realtime_stage_stream_set_audio_callback(aws_ivs_realtime_stage_stream* stage_stream, aws_ivs_realtime_audio_cb callback, uintptr_t user_data, aws_ivs_realtime_error** out_error) {
    return aws_ivs_realtime_stage_stream_set_audio_callback(stage_stream, callback, (void*)user_data, out_error);
}
*/
import "C"

import (
	"runtime/cgo"
	"unsafe"
)

func rawAudioSourceCreate(samplesPerSec uint32, numChannels int, format PCMFormat) (unsafe.Pointer, error) {
	var out *C.aws_ivs_realtime_audio_source
	var cErr *C.aws_ivs_realtime_error
	if !bool(C.aws_ivs_realtime_audio_source_create(C.uint32_t(samplesPerSec), C.size_t(numChannels), C.aws_ivs_realtime_pcm_format(format), &out, &cErr)) {
		return nil, takeError(cErr)
	}
	return unsafe.Pointer(out), nil
}

func rawAudioSourcePushBuffer(ptr unsafe.Pointer, data []byte, numFrames int, pts int64) error {
	var dataPtr *C.uint8_t
	if len(data) > 0 {
		dataPtr = (*C.uint8_t)(unsafe.Pointer(&data[0]))
	}
	var cErr *C.aws_ivs_realtime_error
	if !bool(C.aws_ivs_realtime_audio_source_push_buffer((*C.aws_ivs_realtime_audio_source)(ptr), dataPtr, C.size_t(len(data)), C.size_t(numFrames), C.int64_t(pts), &cErr)) {
		return takeError(cErr)
	}
	return nil
}

func rawAudioSourceDestroy(ptr unsafe.Pointer) {
	C.aws_ivs_realtime_audio_source_destroy((*C.aws_ivs_realtime_audio_source)(ptr))
}

func rawChannelTranscriberCreate(participantID string) (unsafe.Pointer, error) {
	cParticipantID := C.CString(participantID)
	defer C.free(unsafe.Pointer(cParticipantID))
	var out *C.aws_ivs_realtime_channel_transcriber
	var cErr *C.aws_ivs_realtime_error
	if !bool(C.aws_ivs_realtime_channel_transcriber_create(cParticipantID, &out, &cErr)) {
		return nil, takeError(cErr)
	}
	return unsafe.Pointer(out), nil
}

func rawChannelTranscriberGetStrategy(ptr unsafe.Pointer) (unsafe.Pointer, error) {
	var out *C.aws_ivs_realtime_stage_strategy
	var cErr *C.aws_ivs_realtime_error
	if !bool(C.aws_ivs_realtime_channel_transcriber_get_strategy((*C.aws_ivs_realtime_channel_transcriber)(ptr), &out, &cErr)) {
		return nil, takeError(cErr)
	}
	return unsafe.Pointer(out), nil
}

func rawChannelTranscriberWriteTranscription(ptr unsafe.Pointer, startMs int64, endMs int64, languageCode string, text string, utteranceID string) error {
	cLanguageCode := C.CString(languageCode)
	defer C.free(unsafe.Pointer(cLanguageCode))
	cText := C.CString(text)
	defer C.free(unsafe.Pointer(cText))
	cUtteranceID := C.CString(utteranceID)
	defer C.free(unsafe.Pointer(cUtteranceID))
	var cErr *C.aws_ivs_realtime_error
	if !bool(C.aws_ivs_realtime_channel_transcriber_write_transcription((*C.aws_ivs_realtime_channel_transcriber)(ptr), C.int64_t(startMs), C.int64_t(endMs), cLanguageCode, cText, cUtteranceID, &cErr)) {
		return takeError(cErr)
	}
	return nil
}

func rawChannelTranscriberDestroy(ptr unsafe.Pointer) {
	C.aws_ivs_realtime_channel_transcriber_destroy((*C.aws_ivs_realtime_channel_transcriber)(ptr))
}

func rawVersion() (string, error) {
	var out *C.char
	var cErr *C.aws_ivs_realtime_error
	if !bool(C.aws_ivs_realtime_get_version(&out, &cErr)) {
		return "", takeError(cErr)
	}
	return C.GoString(out), nil
}

func rawLocalSubtitleStreamCreate() (unsafe.Pointer, error) {
	var out *C.aws_ivs_realtime_local_subtitle_stream
	var cErr *C.aws_ivs_realtime_error
	if !bool(C.aws_ivs_realtime_local_subtitle_stream_create(&out, &cErr)) {
		return nil, takeError(cErr)
	}
	return unsafe.Pointer(out), nil
}

func rawLocalSubtitleStreamGetStreamID(ptr unsafe.Pointer) (string, error) {
	var out *C.char
	var cErr *C.aws_ivs_realtime_error
	if !bool(C.aws_ivs_realtime_local_subtitle_stream_get_stream_id((*C.aws_ivs_realtime_local_subtitle_stream)(ptr), &out, &cErr)) {
		return "", takeError(cErr)
	}
	return C.GoString(out), nil
}

func rawLocalSubtitleStreamSendCue(ptr unsafe.Pointer, cue unsafe.Pointer, handle cgo.Handle, install bool) error {
	callback := C.cGetCueSentCb()
	if !install {
		callback = nil
	}
	var cErr *C.aws_ivs_realtime_error
	if !bool(C.cw_aws_ivs_realtime_local_subtitle_stream_send_cue((*C.aws_ivs_realtime_local_subtitle_stream)(ptr), (*C.aws_ivs_realtime_subtitle_cue)(cue), callback, C.uintptr_t(handle), &cErr)) {
		return takeError(cErr)
	}
	return nil
}

func rawLocalSubtitleStreamDestroy(ptr unsafe.Pointer) {
	C.aws_ivs_realtime_local_subtitle_stream_destroy((*C.aws_ivs_realtime_local_subtitle_stream)(ptr))
}

func rawStageCreate(token string, stageStrategy unsafe.Pointer, callbacks cgo.Handle) (unsafe.Pointer, error) {
	cToken := C.CString(token)
	defer C.free(unsafe.Pointer(cToken))
	var out *C.aws_ivs_realtime_stage
	var cErr *C.aws_ivs_realtime_error
	if !bool(C.cw_aws_ivs_realtime_stage_create(cToken, (*C.aws_ivs_realtime_stage_strategy)(stageStrategy), C.uintptr_t(callbacks), &out, &cErr)) {
		return nil, takeError(cErr)
	}
	return unsafe.Pointer(out), nil
}

func rawStageSetAudioCallback(ptr unsafe.Pointer, handle cgo.Handle, install bool) error {
	callback := C.cGetAudioCb()
	if !install {
		callback = nil
	}
	var cErr *C.aws_ivs_realtime_error
	if !bool(C.cw_aws_ivs_realtime_stage_set_audio_callback((*C.aws_ivs_realtime_stage)(ptr), callback, C.uintptr_t(handle), &cErr)) {
		return takeError(cErr)
	}
	return nil
}

func rawStageJoin(ptr unsafe.Pointer) error {
	var cErr *C.aws_ivs_realtime_error
	if !bool(C.aws_ivs_realtime_stage_join((*C.aws_ivs_realtime_stage)(ptr), &cErr)) {
		return takeError(cErr)
	}
	return nil
}

func rawStageRefreshStrategy(ptr unsafe.Pointer) error {
	var cErr *C.aws_ivs_realtime_error
	if !bool(C.aws_ivs_realtime_stage_refresh_strategy((*C.aws_ivs_realtime_stage)(ptr), &cErr)) {
		return takeError(cErr)
	}
	return nil
}

func rawStageLeave(ptr unsafe.Pointer) error {
	var cErr *C.aws_ivs_realtime_error
	if !bool(C.aws_ivs_realtime_stage_leave((*C.aws_ivs_realtime_stage)(ptr), &cErr)) {
		return takeError(cErr)
	}
	return nil
}

func rawStageDestroy(ptr unsafe.Pointer) {
	C.aws_ivs_realtime_stage_destroy((*C.aws_ivs_realtime_stage)(ptr))
}

func rawPublishStreamsSetAudio(ptr unsafe.Pointer, audio unsafe.Pointer) error {
	var cErr *C.aws_ivs_realtime_error
	if !bool(C.aws_ivs_realtime_publish_streams_set_audio((*C.aws_ivs_realtime_publish_streams)(ptr), (*C.aws_ivs_realtime_audio_source)(audio), &cErr)) {
		return takeError(cErr)
	}
	return nil
}

func rawPublishStreamsAddSubtitleStream(ptr unsafe.Pointer, subtitleStream unsafe.Pointer) error {
	var cErr *C.aws_ivs_realtime_error
	if !bool(C.aws_ivs_realtime_publish_streams_add_subtitle_stream((*C.aws_ivs_realtime_publish_streams)(ptr), (*C.aws_ivs_realtime_local_subtitle_stream)(subtitleStream), &cErr)) {
		return takeError(cErr)
	}
	return nil
}

func rawStageStrategyCreate(callbacks cgo.Handle) (unsafe.Pointer, error) {
	var out *C.aws_ivs_realtime_stage_strategy
	var cErr *C.aws_ivs_realtime_error
	if !bool(C.cw_aws_ivs_realtime_stage_strategy_create(C.uintptr_t(callbacks), &out, &cErr)) {
		return nil, takeError(cErr)
	}
	return unsafe.Pointer(out), nil
}

func rawStageStrategyDestroy(ptr unsafe.Pointer) {
	C.aws_ivs_realtime_stage_strategy_destroy((*C.aws_ivs_realtime_stage_strategy)(ptr))
}

func rawStageStreamClone(source unsafe.Pointer) (unsafe.Pointer, error) {
	var out *C.aws_ivs_realtime_stage_stream
	var cErr *C.aws_ivs_realtime_error
	if !bool(C.aws_ivs_realtime_stage_stream_clone((*C.aws_ivs_realtime_stage_stream)(source), &out, &cErr)) {
		return nil, takeError(cErr)
	}
	return unsafe.Pointer(out), nil
}

func rawStageStreamGetStreamID(ptr unsafe.Pointer) (string, error) {
	var out *C.char
	var cErr *C.aws_ivs_realtime_error
	if !bool(C.aws_ivs_realtime_stage_stream_get_stream_id((*C.aws_ivs_realtime_stage_stream)(ptr), &out, &cErr)) {
		return "", takeError(cErr)
	}
	return C.GoString(out), nil
}

func rawStageStreamGetStreamType(ptr unsafe.Pointer) (StreamType, error) {
	var out C.aws_ivs_realtime_stream_type
	var cErr *C.aws_ivs_realtime_error
	if !bool(C.aws_ivs_realtime_stage_stream_get_stream_type((*C.aws_ivs_realtime_stage_stream)(ptr), &out, &cErr)) {
		return StreamType(0), takeError(cErr)
	}
	return StreamType(out), nil
}

func rawStageStreamGetIsMuted(ptr unsafe.Pointer) (bool, error) {
	var out C.bool
	var cErr *C.aws_ivs_realtime_error
	if !bool(C.aws_ivs_realtime_stage_stream_get_is_muted((*C.aws_ivs_realtime_stage_stream)(ptr), &out, &cErr)) {
		return false, takeError(cErr)
	}
	return bool(out), nil
}

func rawStageStreamSetAudioCallback(ptr unsafe.Pointer, handle cgo.Handle, install bool) error {
	callback := C.cGetAudioCb()
	if !install {
		callback = nil
	}
	var cErr *C.aws_ivs_realtime_error
	if !bool(C.cw_aws_ivs_realtime_stage_stream_set_audio_callback((*C.aws_ivs_realtime_stage_stream)(ptr), callback, C.uintptr_t(handle), &cErr)) {
		return takeError(cErr)
	}
	return nil
}

func rawStageStreamDestroy(ptr unsafe.Pointer) {
	C.aws_ivs_realtime_stage_stream_destroy((*C.aws_ivs_realtime_stage_stream)(ptr))
}

//export goCueSentCb
func goCueSentCb(
	error *C.const_aws_ivs_realtime_error,
	userData C.uintptr_t,
) {
	dispatchCueSent(cgo.Handle(userData), unmarshalError(error))
}

//export goAudioCb
func goAudioCb(
	data *C.const_uint8_t,
	dataSize C.size_t,
	numFrames C.size_t,
	bytesPerSample C.size_t,
	numChannels C.size_t,
	samplesPerSec C.uint32_t,
	timestampMs C.int64_t,
	userData C.uintptr_t,
) {
	dispatchAudio(cgo.Handle(userData), unsafe.Slice((*byte)(unsafe.Pointer(data)), int(dataSize)), int(numFrames), int(bytesPerSample), int(numChannels), uint32(samplesPerSec), int64(timestampMs))
}

//export goConnectionStateChangedCb
func goConnectionStateChangedCb(
	state C.aws_ivs_realtime_connection_state,
	error *C.const_aws_ivs_realtime_error,
	userData C.uintptr_t,
) {
	dispatchConnectionStateChanged(cgo.Handle(userData), ConnectionState(state), unmarshalError(error))
}

//export goParticipantJoinedCb
func goParticipantJoinedCb(
	participant *C.const_aws_ivs_realtime_participant_info,
	userData C.uintptr_t,
) {
	dispatchParticipantJoined(cgo.Handle(userData), unmarshalParticipantInfo(participant))
}

//export goParticipantLeftCb
func goParticipantLeftCb(
	participant *C.const_aws_ivs_realtime_participant_info,
	userData C.uintptr_t,
) {
	dispatchParticipantLeft(cgo.Handle(userData), unmarshalParticipantInfo(participant))
}

//export goParticipantMetadataUpdatedCb
func goParticipantMetadataUpdatedCb(
	participant *C.const_aws_ivs_realtime_participant_info,
	userData C.uintptr_t,
) {
	dispatchParticipantMetadataUpdated(cgo.Handle(userData), unmarshalParticipantInfo(participant))
}

//export goParticipantPublishStateChangedCb
func goParticipantPublishStateChangedCb(
	participant *C.const_aws_ivs_realtime_participant_info,
	publishState C.aws_ivs_realtime_publish_state,
	userData C.uintptr_t,
) {
	dispatchParticipantPublishStateChanged(cgo.Handle(userData), unmarshalParticipantInfo(participant), PublishState(publishState))
}

//export goParticipantSubscribeStateChangedCb
func goParticipantSubscribeStateChangedCb(
	participant *C.const_aws_ivs_realtime_participant_info,
	subscribeState C.aws_ivs_realtime_subscribe_state,
	userData C.uintptr_t,
) {
	dispatchParticipantSubscribeStateChanged(cgo.Handle(userData), unmarshalParticipantInfo(participant), SubscribeState(subscribeState))
}

//export goStreamsAddedCb
func goStreamsAddedCb(
	participant *C.const_aws_ivs_realtime_participant_info,
	streams *C.const_aws_ivs_realtime_stage_stream_ptr,
	streamsCount C.size_t,
	userData C.uintptr_t,
) {
	dispatchStreamsAdded(cgo.Handle(userData), unmarshalParticipantInfo(participant), stageStreamHandles(streams, streamsCount))
}

//export goStreamsRemovedCb
func goStreamsRemovedCb(
	participant *C.const_aws_ivs_realtime_participant_info,
	streams *C.const_aws_ivs_realtime_stage_stream_ptr,
	streamsCount C.size_t,
	userData C.uintptr_t,
) {
	dispatchStreamsRemoved(cgo.Handle(userData), unmarshalParticipantInfo(participant), stageStreamHandles(streams, streamsCount))
}

//export goStreamsMutedChangedCb
func goStreamsMutedChangedCb(
	participant *C.const_aws_ivs_realtime_participant_info,
	streams *C.const_aws_ivs_realtime_stage_stream_ptr,
	streamsCount C.size_t,
	userData C.uintptr_t,
) {
	dispatchStreamsMutedChanged(cgo.Handle(userData), unmarshalParticipantInfo(participant), stageStreamHandles(streams, streamsCount))
}

//export goErrorCb
func goErrorCb(
	error *C.const_aws_ivs_realtime_error,
	userData C.uintptr_t,
) {
	dispatchError(cgo.Handle(userData), unmarshalError(error))
}

//export goSubscriptionTypesCb
func goSubscriptionTypesCb(
	participant *C.const_aws_ivs_realtime_participant_info,
	userData C.uintptr_t,
) C.aws_ivs_realtime_stream_type {
	return C.aws_ivs_realtime_stream_type(dispatchSubscriptionTypes(cgo.Handle(userData), unmarshalParticipantInfo(participant)))
}

//export goShouldPublishCb
func goShouldPublishCb(
	participant *C.const_aws_ivs_realtime_participant_info,
	userData C.uintptr_t,
) C.bool {
	return C.bool(dispatchShouldPublish(cgo.Handle(userData), unmarshalParticipantInfo(participant)))
}

//export goStreamsToPublishCb
func goStreamsToPublishCb(
	participant *C.const_aws_ivs_realtime_participant_info,
	streams *C.aws_ivs_realtime_publish_streams,
	userData C.uintptr_t,
) {
	dispatchStreamsToPublish(cgo.Handle(userData), unmarshalParticipantInfo(participant), unsafe.Pointer(streams))
}

// stageStreamHandles copies a borrowed handle array into a Go slice. The
// handles stay borrowed: they are valid only until the callback returns.
func stageStreamHandles(items *C.const_aws_ivs_realtime_stage_stream_ptr, count C.size_t) []unsafe.Pointer {
	if count == 0 {
		return nil
	}
	cItems := unsafe.Slice(items, int(count))
	result := make([]unsafe.Pointer, int(count))
	for i := range result {
		result[i] = unsafe.Pointer(cItems[i])
	}
	return result
}

// unmarshalError builds a Error from the SDK's callback argument, which is
// valid only until the callback returns, so every string is copied.
func unmarshalError(raw *C.aws_ivs_realtime_error) *Error {
	if raw == nil {
		return nil
	}
	return &Error{
		Code:         ErrorCode(raw.code),
		Type:         ErrorType(raw._type),
		PlatformCode: int32(raw.platform_code),
		IsFatal:      bool(raw.is_fatal),
		Source:       C.GoString(raw.source),
		Message:      C.GoString(raw.message),
	}
}

// unmarshalParticipantInfo builds a ParticipantInfo from the SDK's callback
// argument, which is valid only until the callback returns, so every string is
// copied.
func unmarshalParticipantInfo(raw *C.aws_ivs_realtime_participant_info) ParticipantInfo {
	var attributes map[string]string
	if raw.attributes_count > 0 {
		attributes = make(map[string]string, raw.attributes_count)
		keys := unsafe.Slice(raw.attributes_keys, int(raw.attributes_count))
		values := unsafe.Slice(raw.attributes_values, int(raw.attributes_count))
		for i := range keys {
			attributes[C.GoString(keys[i])] = C.GoString(values[i])
		}
	}
	return ParticipantInfo{
		ParticipantID: C.GoString(raw.participant_id),
		UserID:        C.GoString(raw.user_id),
		IsLocal:       bool(raw.is_local),
		Attributes:    attributes,
	}
}

// takeError copies an error the SDK returned through out_error, then frees it.
func takeError(raw *C.aws_ivs_realtime_error) error {
	defer C.aws_ivs_realtime_error_destroy(raw)
	return unmarshalError(raw)
}
