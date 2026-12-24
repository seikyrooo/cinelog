import 'package:flutter/material.dart';
import '../services/api_service.dart';
import '../theme/app_theme.dart';

const _monthNames = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];

class StatsScreen extends StatefulWidget {
  const StatsScreen({super.key});

  @override
  State<StatsScreen> createState() => _StatsScreenState();
}

class _StatsScreenState extends State<StatsScreen> {
  Map<String, dynamic>? _stats;
  List<int> _years = [];
  int? _year;
  bool _loading = true;
  bool _failed = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load({int? year}) async {
    setState(() {
      _loading = true;
      _failed = false;
    });
    final data = await ApiService.fetchStats(year: year);
    if (!mounted) return;
    setState(() {
      _loading = false;
      if (data == null) {
        _failed = true;
        return;
      }
      _stats = data;
      _year = year;
      _years = ((data['available_years'] as List?) ?? []).map((e) => (e as num).toInt()).toList();
    });
  }

  static String _plural(int n, String word) => '$n $word${n == 1 ? '' : 's'}';

  int _int(String key) => (_stats?[key] as num?)?.toInt() ?? 0;
  double _double(String key) => (_stats?[key] as num?)?.toDouble() ?? 0;

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Stats')),
      body: _stats == null
          ? Center(
              child: _loading
                  ? const CircularProgressIndicator()
                  : Column(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        const Text('Could not load your stats.', style: TextStyle(color: AppColors.textSecondary)),
                        TextButton(onPressed: () => _load(), child: const Text('Try again')),
                      ],
                    ),
            )
          : RefreshIndicator(
              onRefresh: () => _load(year: _year),
              child: ListView(
                padding: const EdgeInsets.fromLTRB(20, 4, 20, 32),
                children: [
                  _header(),
                  if (_years.isNotEmpty) ...[const SizedBox(height: 14), _yearChips()],
                  if (_failed) ...[
                    const SizedBox(height: 12),
                    const Text('Could not load that period.', style: TextStyle(color: AppColors.danger, fontSize: 13)),
                  ],
                  const SizedBox(height: 20),
                  _figures(),
                  const SizedBox(height: 24),
                  _monthsPanel(),
                  const SizedBox(height: 16),
                  _genresPanel(),
                  if (_year != null) ...[
                    const SizedBox(height: 16),
                    const Text(
                      'A year counts the movies finished in it and the episodes you ticked off in it. '
                      'Episodes ticked off before Cinelog kept episode dates count in the year their show was completed.',
                      style: TextStyle(color: AppColors.textMuted, fontSize: 12, height: 1.5),
                    ),
                  ],
                  if (_int('movies_missing_runtime') > 0) ...[
                    const SizedBox(height: 12),
                    Text(
                      '${_plural(_int('movies_missing_runtime'), 'finished movie')} without a runtime yet, left out of the hours above.',
                      style: const TextStyle(color: AppColors.textMuted, fontSize: 12, height: 1.5),
                    ),
                  ],
                ],
              ),
            ),
    );
  }

  Widget _header() {
    final byStatus = (_stats?['by_status'] as Map?) ?? {};
    final subtitle = _year == null
        ? '${_int('total_entries')} titles in your library, ${(byStatus['completed'] as num?)?.toInt() ?? 0} of them finished.'
        : '${_plural(_int('movies_completed'), 'movie')} and ${_int('series_completed')} series marked completed in $_year.';
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          _year == null ? "What you've watched" : 'What you finished in $_year',
          style: headingFont(fontSize: 26, fontWeight: FontWeight.w700, letterSpacing: -0.6, height: 1.15),
        ),
        const SizedBox(height: 6),
        Text(subtitle, style: const TextStyle(color: AppColors.textSecondary, fontSize: 13.5)),
      ],
    );
  }

  Widget _yearChips() {
    Widget chip(String label, int? year) {
      final active = _year == year;
      return Padding(
        padding: const EdgeInsets.only(right: 6),
        child: ChoiceChip(
          label: Text(label),
          selected: active,
          showCheckmark: false,
          onSelected: _loading ? null : (_) => _load(year: year),
          labelStyle: TextStyle(
            color: active ? AppColors.accentInk : AppColors.textSecondary,
            fontWeight: FontWeight.w600,
            fontSize: 13,
          ),
          selectedColor: AppColors.accent,
          backgroundColor: Colors.transparent,
          side: BorderSide(color: active ? AppColors.accent : AppColors.borderLight),
          shape: const StadiumBorder(),
        ),
      );
    }

    return SingleChildScrollView(
      scrollDirection: Axis.horizontal,
      child: Row(children: [chip('All time', null), for (final y in _years) chip('$y', y)]),
    );
  }

  Widget _figures() {
    final hours = _double('watch_hours');
    final rated = _int('rated_count');
    final figures = [
      ('Watched', hours >= 100 ? hours.round().toString() : hours.toStringAsFixed(1), 'h', _int('watch_minutes') < 24 * 60 ? '${_int('watch_minutes')} minutes in all' : 'about ${(hours / 24).toStringAsFixed(1)} days'),
      ('Movies finished', '${_int('movies_completed')}', '', '${_int('series_completed')} series finished'),
      ('Episodes', '${_int('episodes_watched')}', '', _year == null ? 'across every show' : 'ticked off that year'),
      ('Average rating', rated > 0 ? _double('average_rating').toStringAsFixed(1) : '-', rated > 0 ? '/10' : '', 'from ${_plural(rated, 'rating')}'),
    ];
    return GridView.count(
      crossAxisCount: 2,
      shrinkWrap: true,
      physics: const NeverScrollableScrollPhysics(),
      mainAxisSpacing: 10,
      crossAxisSpacing: 10,
      childAspectRatio: 1.45,
      children: [
        for (final f in figures)
          Container(
            padding: const EdgeInsets.all(14),
            decoration: BoxDecoration(
              color: AppColors.bgCard,
              borderRadius: BorderRadius.circular(12),
              border: Border.all(color: AppColors.borderSubtle),
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              mainAxisAlignment: MainAxisAlignment.spaceBetween,
              children: [
                Text(f.$1.toUpperCase(),
                    style: const TextStyle(color: AppColors.textMuted, fontSize: 10.5, fontWeight: FontWeight.w700, letterSpacing: 0.8)),
                Text.rich(TextSpan(children: [
                  TextSpan(text: f.$2, style: headingFont(fontSize: 30, fontWeight: FontWeight.w700, letterSpacing: -0.8)),
                  TextSpan(text: f.$3, style: const TextStyle(color: AppColors.textSecondary, fontSize: 13)),
                ])),
                Text(f.$4, style: const TextStyle(color: AppColors.textSecondary, fontSize: 12), maxLines: 1, overflow: TextOverflow.ellipsis),
              ],
            ),
          ),
      ],
    );
  }

  Widget _panel({required String title, required String subtitle, required Widget child}) {
    return Container(
      padding: const EdgeInsets.all(16),
      decoration: BoxDecoration(
        color: AppColors.bgCard,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: AppColors.borderSubtle),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(title, style: headingFont(fontSize: 17, fontWeight: FontWeight.w700)),
          const SizedBox(height: 2),
          Text(subtitle, style: const TextStyle(color: AppColors.textMuted, fontSize: 12)),
          const SizedBox(height: 14),
          child,
        ],
      ),
    );
  }

  Widget _monthsPanel() {
    final months = ((_stats?['completed_by_month'] as List?) ?? []).cast<Map>();
    final counts = months.map((m) => (m['count'] as num?)?.toInt() ?? 0).toList();
    final most = counts.fold<int>(0, (a, b) => b > a ? b : a);
    return _panel(
      title: 'Finished per month',
      subtitle: _year == null
          ? 'Movies and series marked completed, last 12 months.'
          : 'Movies and series marked completed, January to December $_year.',
      child: SizedBox(
        height: 150,
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.end,
          children: [
            for (var i = 0; i < months.length; i++)
              Expanded(
                child: Column(
                  mainAxisAlignment: MainAxisAlignment.end,
                  children: [
                    if (counts[i] > 0)
                      Text('${counts[i]}', style: const TextStyle(fontSize: 10, fontWeight: FontWeight.w700)),
                    const SizedBox(height: 3),
                    Container(
                      margin: const EdgeInsets.symmetric(horizontal: 3),
                      // An empty month keeps a thin stub so it still reads as a month.
                      height: most == 0 ? 2 : (counts[i] / most * 100).clamp(2, 100).toDouble(),
                      decoration: const BoxDecoration(
                        color: AppColors.accent,
                        borderRadius: BorderRadius.vertical(top: Radius.circular(3)),
                      ),
                    ),
                    const SizedBox(height: 6),
                    Text(_monthLabel(months[i]['month'] as String? ?? ''),
                        style: const TextStyle(color: AppColors.textMuted, fontSize: 9.5)),
                  ],
                ),
              ),
          ],
        ),
      ),
    );
  }

  String _monthLabel(String key) {
    final m = int.tryParse(key.split('-').last);
    return m != null && m >= 1 && m <= 12 ? _monthNames[m - 1].substring(0, 1) : '';
  }

  Widget _genresPanel() {
    final genres = ((_stats?['top_genres'] as List?) ?? []).cast<Map>();
    return _panel(
      title: 'Top genres',
      subtitle: _year == null ? 'From what you watched or are watching.' : 'From the titles finished in $_year.',
      child: genres.isEmpty
          ? const Text('Genres show up once the titles are looked up on TMDB.',
              style: TextStyle(color: AppColors.textSecondary, fontSize: 13))
          : Column(
              children: [
                for (final g in genres)
                  Container(
                    padding: const EdgeInsets.symmetric(vertical: 9),
                    decoration: const BoxDecoration(border: Border(bottom: BorderSide(color: AppColors.borderSubtle))),
                    child: Row(
                      children: [
                        Expanded(child: Text('${g['name']}', style: const TextStyle(fontSize: 14))),
                        Text('${g['count']}', style: const TextStyle(fontWeight: FontWeight.w700)),
                      ],
                    ),
                  ),
              ],
            ),
    );
  }
}
