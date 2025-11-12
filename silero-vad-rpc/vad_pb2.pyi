from google.protobuf.internal import enum_type_wrapper as _enum_type_wrapper
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class AudioEncode(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    PCM: _ClassVar[AudioEncode]
    OPUS: _ClassVar[AudioEncode]
PCM: AudioEncode
OPUS: AudioEncode

class DetectRequest(_message.Message):
    __slots__ = ("encode", "sample_rate", "data")
    ENCODE_FIELD_NUMBER: _ClassVar[int]
    SAMPLE_RATE_FIELD_NUMBER: _ClassVar[int]
    DATA_FIELD_NUMBER: _ClassVar[int]
    encode: AudioEncode
    sample_rate: int
    data: bytes
    def __init__(self, encode: _Optional[_Union[AudioEncode, str]] = ..., sample_rate: _Optional[int] = ..., data: _Optional[bytes] = ...) -> None: ...

class DetectResponse(_message.Message):
    __slots__ = ("prob",)
    PROB_FIELD_NUMBER: _ClassVar[int]
    prob: float
    def __init__(self, prob: _Optional[float] = ...) -> None: ...
