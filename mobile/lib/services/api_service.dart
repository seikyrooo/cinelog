import 'dart:convert';
import 'package:flutter/foundation.dart';
import 'package:http/http.dart' as http;
import 'package:shared_preferences/shared_preferences.dart';
import '../models/media_item.dart';

// Signs the user out when the API answers 401 to a request that carried a token,
// which happens once the token expires or the password was changed elsewhere.
class _SessionClient extends http.BaseClient {
  final http.Client _inner = http.Client();

  @override
  Future<http.StreamedResponse> send(http.BaseRequest request) async {
    final resp = await _inner.send(request);
    if (resp.statusCode == 401 && request.headers.containsKey('Authorization')) {
      await ApiService.endSession();
    }
    return resp;
  }
}

final _client = _SessionClient();

class ApiService {
  static String baseUrl = const String.fromEnvironment('CINELOG_API', defaultValue: 'https://cinelog.dwikooo.cloud/api');

  // Tokens last 72 hours; one older than 12 hours is swapped for a fresh one.
  static const _refreshAfter = Duration(hours: 12);
  static const _tokenLifetime = Duration(hours: 72);

  // Bumped whenever the session ends, so screens can drop what they show.
  static final ValueNotifier<int> sessionEnded = ValueNotifier(0);

  static Future<void> endSession() async {
    if (await getToken() == null) return;
    await logout();
    sessionEnded.value++;
  }

  static DateTime? _tokenExpiry(String token) {
    try {
      final parts = token.split('.');
      if (parts.length != 3) return null;
      final payload = jsonDecode(utf8.decode(base64Url.decode(base64Url.normalize(parts[1]))));
      final exp = payload['exp'];
      return exp is num ? DateTime.fromMillisecondsSinceEpoch(exp.toInt() * 1000) : null;
    } catch (_) {
      return null;
    }
  }

  static Future<void> refreshIfOld() async {
    final token = await getToken();
    if (token == null) return;
    final expiry = _tokenExpiry(token);
    if (expiry == null) return;
    if (expiry.isBefore(DateTime.now())) {
      await endSession();
      return;
    }
    final issued = expiry.subtract(_tokenLifetime);
    if (DateTime.now().difference(issued) < _refreshAfter) return;
    try {
      final resp = await _client.post(
        Uri.parse('$baseUrl/auth/refresh'),
        headers: {'Authorization': 'Bearer $token'},
      );
      if (resp.statusCode == 200) {
        final fresh = jsonDecode(resp.body)['token'];
        if (fresh is String) await setToken(fresh);
      }
    } catch (_) {}
  }

  static Future<String?> getToken() async {
    final prefs = await SharedPreferences.getInstance();
    return prefs.getString('jwt_token');
  }

  static Future<void> setToken(String token) async {
    final prefs = await SharedPreferences.getInstance();
    await prefs.setString('jwt_token', token);
  }

  static Future<String?> getUsername() async {
    final prefs = await SharedPreferences.getInstance();
    return prefs.getString('user_username');
  }

  static Future<String?> getEmail() async {
    final prefs = await SharedPreferences.getInstance();
    return prefs.getString('user_email');
  }

  static Future<void> setUserData({String? username, String? email, String? avatarUrl}) async {
    final prefs = await SharedPreferences.getInstance();
    if (username != null) await prefs.setString('user_username', username);
    if (email != null) await prefs.setString('user_email', email);
    if (avatarUrl != null) await prefs.setString('user_avatar', avatarUrl);
  }

  static Future<void> logout() async {
    final prefs = await SharedPreferences.getInstance();
    await prefs.remove('jwt_token');
    await prefs.remove('user_username');
    await prefs.remove('user_email');
    await prefs.remove('user_avatar');
  }

  static Future<Map<String, dynamic>> login(String email, String password) async {
    final url = Uri.parse('$baseUrl/auth/login');
    try {
      final resp = await _client.post(
        url,
        headers: {'Content-Type': 'application/json'},
        body: jsonEncode({'email': email, 'password': password}),
      );

      final data = jsonDecode(resp.body);
      if (resp.statusCode == 200 && data['token'] != null) {
        await setToken(data['token']);
        if (data['user'] != null) {
          await setUserData(
            username: data['user']['username'],
            email: data['user']['email'],
            avatarUrl: data['user']['avatar_url'],
          );
        }
        return {'success': true, 'token': data['token'], 'user': data['user']};
      }
      return {'success': false, 'error': data['error'] ?? 'Login failed'};
    } catch (e) {
      return {'success': false, 'error': 'Could not reach the server'};
    }
  }

  static Future<Map<String, dynamic>> register(String username, String email, String password) async {
    final url = Uri.parse('$baseUrl/auth/register');
    try {
      final resp = await _client.post(
        url,
        headers: {'Content-Type': 'application/json'},
        body: jsonEncode({'username': username, 'email': email, 'password': password}),
      );

      final data = jsonDecode(resp.body);
      if (resp.statusCode == 201) {
        return {'success': true, 'message': data['message'] ?? 'Account created'};
      }
      return {'success': false, 'error': data['error'] ?? 'Registration failed'};
    } catch (e) {
      return {'success': false, 'error': 'Could not reach the server'};
    }
  }

  static Future<List<MediaItem>> searchMedia(String query, {String type = 'all'}) async {
    final url = Uri.parse('$baseUrl/search?q=${Uri.encodeComponent(query)}&type=$type');
    try {
      final resp = await _client.get(url);
      if (resp.statusCode == 200) {
        final data = jsonDecode(resp.body);
        final List results = data['data'] ?? [];
        return results.map((e) => MediaItem.fromSearchJson(e)).toList();
      }
    } catch (_) {}
    return [];
  }

  static Future<Map<String, dynamic>?> fetchMediaDetail(int id, String mediaType) async {
    final url = Uri.parse('$baseUrl/detail?id=$id&type=$mediaType');
    try {
      final resp = await _client.get(url);
      if (resp.statusCode == 200) {
        final data = jsonDecode(resp.body);
        return data['data'];
      }
    } catch (_) {}
    return null;
  }

  static Future<List<dynamic>> fetchTVSeasonEpisodes(int tmdbId, int seasonNumber) async {
    final url = Uri.parse('$baseUrl/tv/season?id=$tmdbId&season=$seasonNumber');
    try {
      final resp = await _client.get(url);
      if (resp.statusCode == 200) {
        final data = jsonDecode(resp.body);
        return data['data'] ?? [];
      }
    } catch (_) {}
    return [];
  }

  static Future<List<WatchlistItem>> getWatchlist({
    String? status,
    bool favoriteOnly = false,
    String? mediaType,
  }) async {
    final token = await getToken();
    if (token == null) return [];

    List<String> queryParts = [];
    if (status != null && status.isNotEmpty && status != 'all') {
      queryParts.add('status=$status');
    }
    if (favoriteOnly) {
      queryParts.add('favorite=true');
    }
    if (mediaType != null && mediaType.isNotEmpty && mediaType != 'all') {
      queryParts.add('media_type=$mediaType');
    }

    final queryStr = queryParts.isNotEmpty ? '?${queryParts.join('&')}' : '';
    final url = Uri.parse('$baseUrl/user/watchlist$queryStr');
    try {
      final resp = await _client.get(
        url,
        headers: {'Authorization': 'Bearer $token'},
      );

      if (resp.statusCode == 200) {
        final data = jsonDecode(resp.body);
        final List results = data['data'] ?? [];
        return results.map((e) => WatchlistItem.fromJson(e)).toList();
      }
    } catch (_) {}
    return [];
  }

  static Future<bool> addToWatchlist({
    required MediaItem item,
    required String status,
    required double rating,
    required bool favorite,
    required String notes,
    int seasonWatched = 1,
    int episodesWatched = 0,
    int totalEpisodes = 0,
    String director = '',
    String cast = '',
    String nextAirDate = '',
    String nextEpisodeName = '',
    bool isPublicFeed = true,
  }) async {
    final token = await getToken();
    if (token == null) return false;

    final url = Uri.parse('$baseUrl/user/watchlist');
    try {
      final resp = await _client.post(
        url,
        headers: {
          'Content-Type': 'application/json',
          'Authorization': 'Bearer $token',
        },
        body: jsonEncode({
          'tmdb_id': item.tmdbId,
          'media_type': item.mediaType,
          'title': item.title,
          'overview': item.overview,
          'poster_path': item.posterPath,
          'backdrop_path': item.backdropPath,
          'release_date': item.releaseDate,
          'vote_average': item.voteAverage,
          'director': director.isNotEmpty ? director : item.director,
          'cast': cast.isNotEmpty ? cast : item.cast,
          'total_seasons': item.totalSeasons,
          'next_air_date': nextAirDate.isNotEmpty ? nextAirDate : item.nextAirDate,
          'next_episode_name': nextEpisodeName.isNotEmpty ? nextEpisodeName : item.nextEpisodeName,
          'status': status,
          'rating': rating,
          'favorite': favorite,
          'notes': notes,
          'review': notes,
          'is_public_feed': isPublicFeed,
          'season_watched': seasonWatched,
          'episodes_watched': episodesWatched,
          'total_episodes': totalEpisodes > 0 ? totalEpisodes : item.totalEpisodes,
        }),
      );

      return resp.statusCode == 200 || resp.statusCode == 201;
    } catch (_) {
      return false;
    }
  }

  static Future<bool> updateWatchlist({
    required int id,
    required String status,
    required double rating,
    required bool favorite,
    required String notes,
    int seasonWatched = 1,
    int episodesWatched = 0,
    int totalEpisodes = 0,
    bool isPublicFeed = true,
  }) async {
    final token = await getToken();
    if (token == null) return false;

    final url = Uri.parse('$baseUrl/user/watchlist/$id');
    try {
      final resp = await _client.put(
        url,
        headers: {
          'Content-Type': 'application/json',
          'Authorization': 'Bearer $token',
        },
        body: jsonEncode({
          'status': status,
          'rating': rating,
          'favorite': favorite,
          'notes': notes,
          'review': notes,
          'is_public_feed': isPublicFeed,
          'season_watched': seasonWatched,
          'episodes_watched': episodesWatched,
          'total_episodes': totalEpisodes,
        }),
      );

      return resp.statusCode == 200;
    } catch (_) {
      return false;
    }
  }

  static Future<bool> incrementEpisodeProgress(int id) async {
    final token = await getToken();
    if (token == null) return false;

    final url = Uri.parse('$baseUrl/user/watchlist/$id/progress');
    try {
      final resp = await _client.put(
        url,
        headers: {'Authorization': 'Bearer $token'},
      );

      return resp.statusCode == 200;
    } catch (_) {
      return false;
    }
  }

  static Future<bool> deleteWatchlist(int id) async {
    final token = await getToken();
    if (token == null) return false;

    final url = Uri.parse('$baseUrl/user/watchlist/$id');
    try {
      final resp = await _client.delete(
        url,
        headers: {'Authorization': 'Bearer $token'},
      );

      return resp.statusCode == 200;
    } catch (_) {
      return false;
    }
  }

  static Future<List<MediaItem>> fetchTrendingMedia({String type = 'all', String time = 'week'}) async {
    final url = Uri.parse('$baseUrl/trending?type=$type&time=$time');
    try {
      final resp = await _client.get(url);
      if (resp.statusCode == 200) {
        final data = jsonDecode(resp.body);
        final List list = data['data'] ?? [];
        return list.map((e) => MediaItem.fromSearchJson(e)).toList();
      }
    } catch (_) {}
    return [];
  }

  static Future<List<MediaItem>> fetchDiscoverMedia({String type = 'movie', String sort = 'popularity.desc'}) async {
    final url = Uri.parse('$baseUrl/discover?type=$type&sort=$sort');
    try {
      final resp = await _client.get(url);
      if (resp.statusCode == 200) {
        final data = jsonDecode(resp.body);
        final List list = data['data'] ?? [];
        return list.map((e) => MediaItem.fromSearchJson(e)).toList();
      }
    } catch (_) {}
    return [];
  }

  static Future<List<CommunityUser>> fetchCommunityUsers({String? query}) async {
    final token = await getToken();
    final url = Uri.parse(query != null && query.isNotEmpty 
      ? '$baseUrl/users/search?q=${Uri.encodeComponent(query)}'
      : '$baseUrl/users/discover');
    
    final headers = <String, String>{};
    if (token != null) {
      headers['Authorization'] = 'Bearer $token';
    }

    try {
      final resp = await _client.get(url, headers: headers);
      if (resp.statusCode == 200) {
        final data = jsonDecode(resp.body);
        final List list = data['data'] ?? [];
        return list.map((e) => CommunityUser.fromJson(e)).toList();
      }
    } catch (_) {}
    return [];
  }

  static Future<List<SocialActivityItem>> fetchSocialActivities({String type = 'following', int limit = 30, int page = 1}) async {
    final token = await getToken();
    final url = Uri.parse('$baseUrl/community/activity?type=$type&limit=$limit&page=$page');
    
    final headers = <String, String>{};
    if (token != null) {
      headers['Authorization'] = 'Bearer $token';
    }

    try {
      final resp = await _client.get(url, headers: headers);
      if (resp.statusCode == 200) {
        final data = jsonDecode(resp.body);
        final List list = data['data'] ?? [];
        return list.map((e) => SocialActivityItem.fromJson(e)).toList();
      }
    } catch (_) {}
    return [];
  }

  static Future<bool> followUser(int userId) async {
    final token = await getToken();
    if (token == null) return false;
    final url = Uri.parse('$baseUrl/me/follow/$userId');
    try {
      final resp = await _client.post(url, headers: {'Authorization': 'Bearer $token'});
      return resp.statusCode == 200 || resp.statusCode == 201;
    } catch (_) {}
    return false;
  }

  static Future<bool> unfollowUser(int userId) async {
    final token = await getToken();
    if (token == null) return false;
    final url = Uri.parse('$baseUrl/me/follow/$userId');
    try {
      final resp = await _client.delete(url, headers: {'Authorization': 'Bearer $token'});
      return resp.statusCode == 200;
    } catch (_) {}
    return false;
  }

  static String getFullImageUrl(MediaItem movie) {
    if (movie.localPosterPath.isNotEmpty) {
      if (movie.localPosterPath.startsWith('http://') || movie.localPosterPath.startsWith('https://')) {
        return movie.localPosterPath;
      }
      final cleanPath = movie.localPosterPath.startsWith('/') ? movie.localPosterPath : '/${movie.localPosterPath}';
      return '$baseUrl$cleanPath';
    }
    if (movie.posterPath.isNotEmpty) {
      if (movie.posterPath.startsWith('http://') || movie.posterPath.startsWith('https://')) {
        return movie.posterPath;
      }
      return 'https://image.tmdb.org/t/p/w500${movie.posterPath.startsWith('/') ? movie.posterPath : '/${movie.posterPath}'}';
    }
    return '';
  }

  static String getFullBackdropUrl(MediaItem movie) {
    if (movie.localBackdropPath.isNotEmpty) {
      if (movie.localBackdropPath.startsWith('http://') || movie.localBackdropPath.startsWith('https://')) {
        return movie.localBackdropPath;
      }
      final cleanPath = movie.localBackdropPath.startsWith('/') ? movie.localBackdropPath : '/${movie.localBackdropPath}';
      return '$baseUrl$cleanPath';
    }
    if (movie.backdropPath.isNotEmpty) {
      if (movie.backdropPath.startsWith('http://') || movie.backdropPath.startsWith('https://')) {
        return movie.backdropPath;
      }
      return 'https://image.tmdb.org/t/p/w780${movie.backdropPath.startsWith('/') ? movie.backdropPath : '/${movie.backdropPath}'}';
    }
    return '';
  }

  static String getAvatarUrl(String avatarPath) {
    if (avatarPath.isEmpty) return '';
    if (avatarPath.startsWith('http://') || avatarPath.startsWith('https://')) {
      return avatarPath;
    }
    if (avatarPath.startsWith('/uploads/')) {
      return '$baseUrl$avatarPath';
    }
    return '$baseUrl/uploads/avatars/$avatarPath';
  }

  static Future<Map<String, String>> _authHeaders() async {
    final token = await getToken();
    return token == null ? {} : {'Authorization': 'Bearer $token'};
  }

  // year == null gives all-time figures.
  static Future<Map<String, dynamic>?> fetchStats({int? year}) async {
    final url = Uri.parse('$baseUrl/me/stats${year != null ? '?year=$year' : ''}');
    try {
      final resp = await _client.get(url, headers: await _authHeaders());
      if (resp.statusCode == 200) {
        return jsonDecode(resp.body)['data'] as Map<String, dynamic>?;
      }
    } catch (_) {}
    return null;
  }

  static Future<List<AppNotification>?> fetchNotifications() async {
    try {
      final resp = await _client.get(Uri.parse('$baseUrl/me/notifications'), headers: await _authHeaders());
      if (resp.statusCode == 200) {
        final List list = jsonDecode(resp.body)['data'] ?? [];
        return list.map((e) => AppNotification.fromJson(e)).toList();
      }
    } catch (_) {}
    return null;
  }

  static Future<int> fetchUnreadNotificationCount() async {
    try {
      final resp = await _client.get(Uri.parse('$baseUrl/me/notifications/unread-count'), headers: await _authHeaders());
      if (resp.statusCode == 200) {
        final n = jsonDecode(resp.body)['unread_count'];
        return n is num ? n.toInt() : 0;
      }
    } catch (_) {}
    return 0;
  }

  static Future<bool> markAllNotificationsRead() async {
    try {
      final resp = await _client.put(Uri.parse('$baseUrl/me/notifications/read-all'), headers: await _authHeaders());
      return resp.statusCode == 200;
    } catch (_) {
      return false;
    }
  }
}
