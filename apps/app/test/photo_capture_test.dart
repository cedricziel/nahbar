import 'dart:io';
import 'dart:typed_data';

import 'package:flutter_test/flutter_test.dart';
import 'package:image_picker_platform_interface/image_picker_platform_interface.dart';
import 'package:nahbar/capture.dart';
import 'package:plugin_platform_interface/plugin_platform_interface.dart';

class _FakeCamera extends ImagePickerPlatform with MockPlatformInterfaceMixin {
  _FakeCamera(this.path);
  final String path;
  ImageSource? source;
  ImagePickerOptions? options;

  @override
  Future<XFile?> getImageFromSource({
    required ImageSource source,
    ImagePickerOptions options = const ImagePickerOptions(),
  }) async {
    this.source = source;
    this.options = options;
    return XFile(path);
  }
}

void main() {
  late ImagePickerPlatform original;
  late Directory cache;
  setUp(() {
    original = ImagePickerPlatform.instance;
    cache = Directory.systemTemp.createTempSync('camera-cache');
  });
  tearDown(() {
    ImagePickerPlatform.instance = original;
    cache.deleteSync(recursive: true);
  });

  // Story: feldapp: Foto aufnehmen
  test('a photo is taken scaled down and the camera copy is removed', () async {
    final file = File('${cache.path}/IMG_0001.JPG')
      ..writeAsBytesSync(Uint8List.fromList(List.filled(64, 9)));
    final camera = _FakeCamera(file.path);
    ImagePickerPlatform.instance = camera;

    final photo = await DeviceCapture().takePhoto();

    expect(camera.source, ImageSource.camera);
    expect(camera.options?.maxWidth, 1600);
    expect(camera.options?.maxHeight, 1600);
    expect(camera.options?.imageQuality, 80);
    expect(photo?.filename, matches(RegExp(r'^foto-.*\.jpg$')));
    expect(photo?.bytes, hasLength(64));
    expect(file.existsSync(), isFalse, reason: 'no copy stays in the cache');
  });
}
