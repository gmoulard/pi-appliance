// This file is part of pi-appliance <https://github.com/gmoulard/pi-appliance>.
// Copyright (c) 2026 Guillaume Moulard.
//
// Licensed under the Creative Commons Attribution-NonCommercial-NoDerivatives
// 4.0 International License (CC BY-NC-ND 4.0), with the additional permissions
// of the LICENSE file at the root of the project: this file may be shared and
// integrated into another project unmodified, keeping this notice and a link to
// the project; modified versions may only be published to propose them to the
// official repository. Commercial use requires a separate licence from the
// author: guillaume@moulard.org.
//
// See <https://creativecommons.org/licenses/by-nc-nd/4.0/> and the LICENSE file.

import 'package:flutter/material.dart';

const framboise = Color(0xFFC71F5D);
const framboiseFoncee = Color(0xFFA8174E);
const ombreFramboise = Color(0xFF7E0F39);
const roseClair = Color(0xFFFCE4EC);
const aubergine = Color(0xFF33141F);
const attenue = Color(0xFF6B3D4E);
const rosePale = Color(0xFFFFF5F7);
const roseLigne = Color(0xFFF0D3DC);
const vert = Color(0xFF1F9D55);
const vertPale = Color(0xFFE2F4EA);
const vertFonce = Color(0xFF17663C);
const jaunePale = Color(0xFFFFF1CC);

const teintes = [
  (Color(0xFF2F6FD6), Color(0xFFE6EEFC)),
  (Color(0xFFD9561C), Color(0xFFFDEBE1)),
  (Color(0xFF1E8A52), Color(0xFFE2F4EA)),
  (Color(0xFF7445CC), Color(0xFFEEE7FB)),
  (Color(0xFFB57F00), Color(0xFFFFF4D1)),
  (Color(0xFF117F80), Color(0xFFDFF3F3)),
];

(Color, Color) teinte(String id) {
  var sum = 0;
  for (final c in id.runes) {
    sum = (sum * 31 + c) % 9973;
  }
  return teintes[sum % teintes.length];
}

const _titre = TextStyle(fontWeight: FontWeight.w800, color: aubergine, height: 1.2, letterSpacing: -0.2);

ThemeData theme() {
  final scheme = ColorScheme.fromSeed(seedColor: framboise).copyWith(
    primary: framboise,
    onPrimary: Colors.white,
    primaryContainer: roseClair,
    onPrimaryContainer: framboiseFoncee,
    secondary: framboiseFoncee,
    onSecondary: Colors.white,
    secondaryContainer: roseClair,
    onSecondaryContainer: framboiseFoncee,
    surface: Colors.white,
    onSurface: aubergine,
    onSurfaceVariant: attenue,
    surfaceContainerLowest: Colors.white,
    surfaceContainerLow: Colors.white,
    surfaceContainer: Colors.white,
    surfaceContainerHigh: Colors.white,
    surfaceContainerHighest: rosePale,
    outline: aubergine,
    outlineVariant: roseLigne,
    error: framboiseFoncee,
  );
  const pilule = StadiumBorder();
  const gras = TextStyle(fontSize: 17, fontWeight: FontWeight.w700);
  final base = ThemeData(colorScheme: scheme, useMaterial3: true);
  return base.copyWith(
    scaffoldBackgroundColor: rosePale,
    textTheme: base.textTheme
        .apply(bodyColor: aubergine, displayColor: aubergine)
        .copyWith(
          headlineSmall: _titre.copyWith(fontSize: 26),
          titleLarge: _titre.copyWith(fontSize: 22),
          titleMedium: _titre.copyWith(fontSize: 18),
          bodyLarge: const TextStyle(fontSize: 17, height: 1.5, color: aubergine),
          bodyMedium: const TextStyle(fontSize: 16, height: 1.5, color: aubergine),
        ),
    appBarTheme: AppBarTheme(
      backgroundColor: rosePale,
      foregroundColor: aubergine,
      surfaceTintColor: Colors.transparent,
      elevation: 0,
      scrolledUnderElevation: 0,
      titleTextStyle: _titre.copyWith(fontSize: 20),
    ),
    filledButtonTheme: FilledButtonThemeData(
      style: FilledButton.styleFrom(
        backgroundColor: framboise,
        foregroundColor: Colors.white,
        minimumSize: const Size(48, 48),
        padding: const EdgeInsets.symmetric(horizontal: 24),
        shape: pilule,
        textStyle: gras,
      ),
    ),
    outlinedButtonTheme: OutlinedButtonThemeData(
      style: OutlinedButton.styleFrom(
        foregroundColor: aubergine,
        minimumSize: const Size(48, 48),
        side: const BorderSide(color: aubergine, width: 2),
        shape: pilule,
        textStyle: gras,
      ),
    ),
    textButtonTheme: TextButtonThemeData(
      style: TextButton.styleFrom(foregroundColor: framboiseFoncee, minimumSize: const Size(44, 44), textStyle: gras),
    ),
    inputDecorationTheme: InputDecorationTheme(
      filled: true,
      fillColor: Colors.white,
      contentPadding: const EdgeInsets.symmetric(horizontal: 14, vertical: 14),
      border: OutlineInputBorder(borderRadius: BorderRadius.circular(14), borderSide: const BorderSide(color: aubergine, width: 2)),
      enabledBorder:
          OutlineInputBorder(borderRadius: BorderRadius.circular(14), borderSide: const BorderSide(color: aubergine, width: 2)),
      focusedBorder:
          OutlineInputBorder(borderRadius: BorderRadius.circular(14), borderSide: const BorderSide(color: framboise, width: 3)),
    ),
    dialogTheme: DialogThemeData(
      backgroundColor: Colors.white,
      surfaceTintColor: Colors.transparent,
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(28)),
      titleTextStyle: _titre.copyWith(fontSize: 20),
    ),
    bottomSheetTheme: const BottomSheetThemeData(
      backgroundColor: Colors.white,
      surfaceTintColor: Colors.transparent,
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.vertical(top: Radius.circular(28))),
    ),
    popupMenuTheme: PopupMenuThemeData(
      color: Colors.white,
      surfaceTintColor: Colors.transparent,
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(16)),
    ),
    snackBarTheme: SnackBarThemeData(
      backgroundColor: aubergine,
      contentTextStyle: const TextStyle(color: Colors.white, fontSize: 16),
      actionTextColor: roseClair,
      behavior: SnackBarBehavior.floating,
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(16)),
    ),
    progressIndicatorTheme: const ProgressIndicatorThemeData(color: framboise, linearTrackColor: roseClair),
    listTileTheme: const ListTileThemeData(iconColor: framboise, minVerticalPadding: 12),
    dividerTheme: const DividerThemeData(color: roseLigne),
  );
}

class Symbole extends StatelessWidget {
  const Symbole({super.key, this.size = 40});
  final double size;

  @override
  Widget build(BuildContext context) => Semantics(
        label: 'pi-appliance',
        image: true,
        child: CustomPaint(size: Size.square(size), painter: const _Maison()),
      );
}

class _Maison extends CustomPainter {
  const _Maison();

  @override
  void paint(Canvas canvas, Size size) {
    final s = size.width / 100;
    canvas
      ..scale(s)
      ..translate(-10, -12);
    final trait = Paint()
      ..style = PaintingStyle.stroke
      ..strokeCap = StrokeCap.round
      ..strokeJoin = StrokeJoin.round;
    canvas.drawPath(
      Path()
        ..moveTo(16, 56)
        ..lineTo(60, 18)
        ..lineTo(104, 56),
      trait
        ..color = framboise
        ..strokeWidth = 10,
    );
    canvas.drawRRect(RRect.fromLTRBR(28, 52, 92, 106, const Radius.circular(10)), Paint()..color = aubergine);
    canvas.drawRRect(RRect.fromLTRBR(40, 64, 80, 72, const Radius.circular(4)), Paint()..color = Colors.white);
    trait
      ..color = Colors.white
      ..strokeWidth = 8;
    canvas.drawLine(const Offset(52, 72), const Offset(52, 94), trait);
    canvas.drawPath(
      Path()
        ..moveTo(68, 72)
        ..lineTo(68, 90)
        ..quadraticBezierTo(68, 94, 73, 94),
      trait,
    );
  }

  @override
  bool shouldRepaint(_Maison old) => false;
}

class Wordmark extends StatelessWidget {
  const Wordmark({super.key, this.size = 22});
  final double size;

  @override
  Widget build(BuildContext context) => Text.rich(
        TextSpan(children: [
          TextSpan(text: 'pi', style: TextStyle(color: framboise, fontWeight: FontWeight.w800, fontSize: size)),
          TextSpan(text: '-appliance', style: TextStyle(color: aubergine, fontWeight: FontWeight.w400, fontSize: size)),
        ]),
        style: const TextStyle(letterSpacing: -0.4),
      );
}

class Logo extends StatelessWidget {
  const Logo({super.key});

  @override
  Widget build(BuildContext context) => const Row(
        mainAxisSize: MainAxisSize.min,
        children: [Symbole(size: 36), SizedBox(width: 10), Wordmark()],
      );
}

class BoutonPrincipal extends StatefulWidget {
  const BoutonPrincipal({super.key, required this.label, this.icon, this.onPressed, this.sombre = false});
  final String label;
  final IconData? icon;
  final VoidCallback? onPressed;
  final bool sombre;

  @override
  State<BoutonPrincipal> createState() => _BoutonPrincipalState();
}

class _BoutonPrincipalState extends State<BoutonPrincipal> {
  bool _down = false;

  void _set(bool down) {
    if (_down != down) setState(() => _down = down);
  }

  @override
  Widget build(BuildContext context) {
    final enabled = widget.onPressed != null;
    final fond = widget.sombre ? aubergine : framboise;
    final ombre = widget.sombre ? framboise : ombreFramboise;
    final style = FilledButton.styleFrom(
      backgroundColor: fond,
      disabledBackgroundColor: fond.withValues(alpha: 0.5),
      disabledForegroundColor: Colors.white,
      minimumSize: const Size.fromHeight(52),
    );
    final label = Text(widget.label, textAlign: TextAlign.center);
    final button = widget.icon == null
        ? FilledButton(onPressed: widget.onPressed, style: style, child: label)
        : FilledButton.icon(onPressed: widget.onPressed, style: style, icon: Icon(widget.icon), label: label);
    final lift = enabled && !_down ? 4.0 : 2.0;
    return Listener(
      onPointerDown: enabled ? (_) => _set(true) : null,
      onPointerUp: (_) => _set(false),
      onPointerCancel: (_) => _set(false),
      child: AnimatedContainer(
        duration: const Duration(milliseconds: 60),
        transform: Matrix4.translationValues(0, 4 - lift, 0),
        decoration: BoxDecoration(
          borderRadius: BorderRadius.circular(999),
          boxShadow: [if (enabled) BoxShadow(color: ombre, offset: Offset(0, lift))],
        ),
        child: button,
      ),
    );
  }
}

class BoutonSecondaire extends StatelessWidget {
  const BoutonSecondaire({super.key, required this.label, this.icon, this.onPressed});
  final String label;
  final IconData? icon;
  final VoidCallback? onPressed;

  @override
  Widget build(BuildContext context) {
    final style = FilledButton.styleFrom(
      backgroundColor: roseClair,
      foregroundColor: framboiseFoncee,
      minimumSize: const Size.fromHeight(48),
    );
    final label = Text(this.label, textAlign: TextAlign.center);
    return icon == null
        ? FilledButton(onPressed: onPressed, style: style, child: label)
        : FilledButton.icon(onPressed: onPressed, style: style, icon: Icon(icon), label: label);
  }
}

class Carte extends StatelessWidget {
  const Carte({super.key, required this.child, this.onTap, this.fond, this.padding = const EdgeInsets.all(16)});
  final Widget child;
  final VoidCallback? onTap;
  final Color? fond;
  final EdgeInsets padding;

  @override
  Widget build(BuildContext context) {
    final radius = BorderRadius.circular(24);
    return DecoratedBox(
      decoration: BoxDecoration(
        borderRadius: radius,
        boxShadow: fond == null ? const [BoxShadow(color: roseLigne, offset: Offset(0, 3))] : null,
      ),
      child: Material(
        color: fond ?? Colors.white,
        borderRadius: radius,
        clipBehavior: Clip.antiAlias,
        child: InkWell(onTap: onTap, child: Padding(padding: padding, child: child)),
      ),
    );
  }
}

class Bandeau extends StatelessWidget {
  const Bandeau({super.key, required this.titre, this.texte, this.icone});
  final String titre;
  final String? texte;
  final Widget? icone;

  @override
  Widget build(BuildContext context) => Container(
        padding: const EdgeInsets.all(22),
        decoration: BoxDecoration(
          color: framboise,
          borderRadius: BorderRadius.circular(28),
          boxShadow: const [BoxShadow(color: ombreFramboise, offset: Offset(0, 4))],
        ),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            if (icone != null) ...[
              Container(
                padding: const EdgeInsets.all(8),
                decoration: BoxDecoration(
                  color: Colors.white,
                  borderRadius: BorderRadius.circular(16),
                  boxShadow: const [BoxShadow(color: ombreFramboise, offset: Offset(0, 3))],
                ),
                child: icone,
              ),
              const SizedBox(width: 14),
            ],
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(titre, style: _titre.copyWith(color: Colors.white, fontSize: 22)),
                  if (texte != null) ...[
                    const SizedBox(height: 6),
                    Text(texte!, style: const TextStyle(color: Colors.white, fontSize: 16, height: 1.45)),
                  ],
                ],
              ),
            ),
          ],
        ),
      );
}

class Tuile extends StatelessWidget {
  const Tuile({super.key, required this.icon, required this.couleur, this.size = 52, this.ombre});
  final IconData icon;
  final Color couleur;
  final double size;
  final Color? ombre;

  @override
  Widget build(BuildContext context) => Container(
        width: size,
        height: size,
        decoration: BoxDecoration(
          color: couleur,
          borderRadius: BorderRadius.circular(size * 0.3),
          boxShadow: ombre == null ? null : [BoxShadow(color: ombre!, offset: const Offset(0, 3))],
        ),
        child: Icon(icon, color: Colors.white, size: size * 0.5),
      );
}

class Etat extends StatelessWidget {
  const Etat({super.key, required this.texte, this.couleur = vert});
  final String texte;
  final Color couleur;

  @override
  Widget build(BuildContext context) => Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Container(width: 10, height: 10, decoration: BoxDecoration(color: couleur, shape: BoxShape.circle)),
          const SizedBox(width: 6),
          Flexible(child: Text(texte, style: const TextStyle(fontSize: 14, color: attenue))),
        ],
      );
}

class Etape extends StatelessWidget {
  const Etape({super.key, required this.numero, required this.titre, required this.texte, this.fond = Colors.white});
  final int numero;
  final String titre;
  final String texte;
  final Color fond;

  @override
  Widget build(BuildContext context) => Container(
        padding: const EdgeInsets.all(18),
        decoration: BoxDecoration(color: fond, borderRadius: BorderRadius.circular(22)),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Container(
              width: 36,
              height: 36,
              alignment: Alignment.center,
              decoration: const BoxDecoration(color: framboise, shape: BoxShape.circle),
              child: Text('$numero', style: const TextStyle(color: Colors.white, fontWeight: FontWeight.w800, fontSize: 17)),
            ),
            const SizedBox(width: 14),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(titre, style: _titre.copyWith(fontSize: 18)),
                  const SizedBox(height: 4),
                  Text(texte, style: const TextStyle(fontSize: 16, height: 1.45, color: aubergine)),
                ],
              ),
            ),
          ],
        ),
      );
}

class Adresse extends StatelessWidget {
  const Adresse(this.texte, {super.key});
  final String texte;

  @override
  Widget build(BuildContext context) => Text(
        texte,
        style: const TextStyle(fontFamily: 'monospace', fontSize: 13, color: attenue),
        overflow: TextOverflow.ellipsis,
      );
}
