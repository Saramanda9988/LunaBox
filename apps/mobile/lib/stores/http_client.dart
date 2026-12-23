import 'dart:io';

import 'package:http/http.dart' as http;

String mobileUserAgent(String version) =>
    'Saramanda9988/LunaBox/$version (mobile) (https://github.com/Saramanda9988/LunaBox)';

class MobileHttpClient extends http.BaseClient {
  MobileHttpClient(this.inner, {required this.version});
  final http.Client inner;
  final Future<String> version;
  @override
  Future<http.StreamedResponse> send(http.BaseRequest request) async {
    request.headers['User-Agent'] = mobileUserAgent(await version);
    return inner.send(request).timeout(const Duration(seconds: 20));
  }

  @override
  void close() => inner.close();
}

void checkResponse(http.Response response) {
  if (response.statusCode < 200 || response.statusCode >= 300) {
    throw HttpException(
      'HTTP ${response.statusCode}',
      uri: response.request?.url,
    );
  }
}
