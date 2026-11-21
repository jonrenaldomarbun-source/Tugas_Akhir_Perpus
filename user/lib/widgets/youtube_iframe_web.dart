// ignore_for_file: deprecated_member_use, avoid_web_libraries_in_flutter
import 'dart:html' as html;
import 'dart:ui_web' as ui_web;
import 'package:flutter/material.dart';

Widget buildYouTubeIframe(String videoId) {
  final viewType = 'youtube-iframe-$videoId';
  
  ui_web.platformViewRegistry.registerViewFactory(
    viewType,
    (int viewId) {
      final iframe = html.IFrameElement()
        ..src = 'https://www.youtube.com/embed/$videoId?autoplay=1&enablejsapi=1&controls=1&fs=1&rel=0&modestbranding=0'
        ..style.border = 'none'
        ..style.width = '100%'
        ..style.height = '100%'
        ..style.pointerEvents = 'auto'
        ..style.display = 'block'
        ..style.touchAction = 'auto'
        ..allow = 'accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share; fullscreen'
        ..allowFullscreen = true;

      return iframe;
    },
  );

  return HtmlElementView(viewType: viewType);
}
