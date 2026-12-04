import 'dart:async';

import 'package:flutter/material.dart';

import 'audio_playback.dart';
import 'download.dart';
import 'theme.dart';

/// Play, pause and seek for one voice memo. The file is fetched on the first
/// tap on play, so opening a list of memos downloads none of them.
class VoiceMemoPlayer extends StatefulWidget {
  const VoiceMemoPlayer({super.key, required this.load});

  final Future<Download> Function() load;

  @override
  State<VoiceMemoPlayer> createState() => _VoiceMemoPlayerState();
}

enum _Phase { idle, loading, ready, failed }

class _VoiceMemoPlayerState extends State<VoiceMemoPlayer> {
  AudioBackend? _backend;
  final _subscriptions = <StreamSubscription<void>>[];
  var _phase = _Phase.idle;
  var _playing = false;
  var _position = Duration.zero;
  Duration? _length;

  @override
  void dispose() {
    for (final s in _subscriptions) {
      s.cancel();
    }
    _backend?.dispose();
    super.dispose();
  }

  Future<void> _toggle() async {
    try {
      if (_phase != _Phase.ready) {
        await _open();
        if (!mounted) return;
      }
      final backend = _backend!;
      setState(() => _playing = !_playing);
      await (_playing ? backend.play() : backend.pause());
    } on Object {
      if (mounted) {
        setState(() {
          _phase = _Phase.failed;
          _playing = false;
        });
      }
    }
  }

  Future<void> _open() async {
    setState(() => _phase = _Phase.loading);
    final file = await widget.load();
    if (!mounted) return;
    final length = await (_backend ??= _connect()).open(file);
    if (!mounted) return;
    setState(() {
      _phase = _Phase.ready;
      _length = length;
    });
  }

  AudioBackend _connect() {
    final backend = audioBackend();
    _subscriptions.addAll([
      backend.onPosition.listen((p) => setState(() => _position = p)),
      backend.onDuration.listen((d) {
        if (d > Duration.zero) setState(() => _length = d);
      }),
      backend.onComplete.listen(
        (_) => setState(() {
          _playing = false;
          _position = Duration.zero;
        }),
      ),
    ]);
    return backend;
  }

  @override
  Widget build(BuildContext context) {
    final length = _length;
    final position = length != null && _position > length ? length : _position;
    return Row(
      children: [
        SizedBox.square(
          dimension: 48,
          child: _phase == _Phase.loading
              ? const Padding(
                  padding: EdgeInsets.all(14),
                  child: CircularProgressIndicator(strokeWidth: 2),
                )
              : IconButton(
                  tooltip: _playing ? 'Pause' : 'Abspielen',
                  icon: Icon(_playing ? Icons.pause : Icons.play_arrow),
                  onPressed: _toggle,
                ),
        ),
        Expanded(
          child: switch (_phase) {
            _Phase.failed => const Text(
              'Das Sprachmemo konnte nicht abgespielt werden.',
              style: TextStyle(color: NahbarColors.rose, fontSize: 12),
            ),
            _Phase.loading => const Text(
              'Sprachmemo wird geladen …',
              style: AppText.small,
            ),
            _ => Slider(
              value: length == null
                  ? 0
                  : position.inMilliseconds / length.inMilliseconds,
              semanticFormatterCallback: (_) => _clock(position),
              onChanged: _phase == _Phase.ready && length != null
                  ? (v) => _backend!.seek(length * v)
                  : null,
            ),
          },
        ),
        if (_phase case _Phase.idle || _Phase.ready)
          Text(
            length == null
                ? _clock(position)
                : '${_clock(position)} / ${_clock(length)}',
            style: AppText.small,
          ),
      ],
    );
  }
}

String _clock(Duration d) =>
    '${d.inMinutes}:${(d.inSeconds % 60).toString().padLeft(2, '0')}';
