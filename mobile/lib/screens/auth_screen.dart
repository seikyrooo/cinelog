import 'package:flutter/material.dart';
import '../services/api_service.dart';
import '../theme/app_theme.dart';

class AuthScreen extends StatefulWidget {
  const AuthScreen({super.key});

  @override
  State<AuthScreen> createState() => _AuthScreenState();
}

class _AuthScreenState extends State<AuthScreen> with AutomaticKeepAliveClientMixin {
  bool _isLogin = true;
  bool _isLoading = false;
  String? _token;
  String? _username;
  String? _email;

  final _usernameController = TextEditingController();
  final _emailController = TextEditingController();
  final _passwordController = TextEditingController();

  @override
  bool get wantKeepAlive => true;

  @override
  void initState() {
    super.initState();
    _loadUserSession();
  }

  @override
  void dispose() {
    _usernameController.dispose();
    _emailController.dispose();
    _passwordController.dispose();
    super.dispose();
  }

  Future<void> _loadUserSession() async {
    final token = await ApiService.getToken();
    final username = await ApiService.getUsername();
    final email = await ApiService.getEmail();

    setState(() {
      _token = token;
      _username = username;
      _email = email;
    });
  }

  Future<void> _submit() async {
    final email = _emailController.text.trim();
    final password = _passwordController.text.trim();

    if (email.isEmpty || password.isEmpty) {
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(content: Text('Please enter both email and password.')),
      );
      return;
    }

    setState(() => _isLoading = true);

    if (_isLogin) {
      final res = await ApiService.login(email, password);
      setState(() => _isLoading = false);

      if (res['success'] == true) {
        await _loadUserSession();
        if (mounted) {
          ScaffoldMessenger.of(context).showSnackBar(
            const SnackBar(content: Text('Signed in.')),
          );
        }
      } else {
        if (mounted) {
          ScaffoldMessenger.of(context).showSnackBar(
            SnackBar(content: Text(res['error'] ?? 'Sign in failed')),
          );
        }
      }
    } else {
      final username = _usernameController.text.trim();
      if (username.isEmpty) {
        setState(() => _isLoading = false);
        ScaffoldMessenger.of(context).showSnackBar(
          const SnackBar(content: Text('Please choose a username.')),
        );
        return;
      }

      final res = await ApiService.register(username, email, password);
      setState(() => _isLoading = false);

      if (res['success'] == true) {
        setState(() => _isLogin = true);
        if (mounted) {
          ScaffoldMessenger.of(context).showSnackBar(
            const SnackBar(content: Text('Account created. Sign in to continue.')),
          );
        }
      } else {
        if (mounted) {
          ScaffoldMessenger.of(context).showSnackBar(
            SnackBar(content: Text(res['error'] ?? 'Registration failed')),
          );
        }
      }
    }
  }

  Future<void> _logout() async {
    final confirm = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        backgroundColor: AppColors.bgSurface,
        title: const Text('Sign out', style: TextStyle(fontWeight: FontWeight.w800, fontSize: 16)),
        content: const Text('Sign out of Cinelog on this device?'),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx, false),
            child: const Text('Cancel', style: TextStyle(color: AppColors.textSecondary)),
          ),
          ElevatedButton(
            style: ElevatedButton.styleFrom(backgroundColor: AppColors.danger),
            onPressed: () => Navigator.pop(ctx, true),
            child: const Text('Sign out'),
          ),
        ],
      ),
    );

    if (confirm == true) {
      await ApiService.logout();
      await _loadUserSession();
    }
  }

  @override
  Widget build(BuildContext context) {
    super.build(context);

    return Scaffold(
      backgroundColor: AppColors.bgPrimary,
      appBar: AppBar(
        backgroundColor: AppColors.bgPrimary,
        title: Text(
          _token != null ? 'Profile' : 'Account',
          style: headingFont(
            fontWeight: FontWeight.w700,
            fontSize: 22,
            letterSpacing: -0.5,
          ),
        ),
      ),
      body: Center(
        child: SingleChildScrollView(
          padding: const EdgeInsets.symmetric(horizontal: 20.0, vertical: 24.0),
          physics: const BouncingScrollPhysics(),
          child: _token != null ? _buildProfileView() : _buildAuthFormView(),
        ),
      ),
    );
  }

  Widget _buildProfileView() {
    final displayName = _username ?? 'cinephile';

    return Column(
      mainAxisAlignment: MainAxisAlignment.center,
      children: [
        // Avatar Ring
        Container(
          width: 90,
          height: 90,
          decoration: BoxDecoration(
            shape: BoxShape.circle,
            color: AppColors.bgSurface,
            border: Border.all(color: AppColors.accent, width: 2),
          ),
          child: Center(
            child: Text(
              displayName.isNotEmpty ? displayName.substring(0, 1).toUpperCase() : 'C',
              style: headingFont(
                color: AppColors.textPrimary,
                fontWeight: FontWeight.w700,
                fontSize: 34,
              ),
            ),
          ),
        ),
        const SizedBox(height: 16),

        Text(
          '@$displayName',
          style: headingFont(
            color: AppColors.textPrimary,
            fontSize: 20,
            fontWeight: FontWeight.w800,
          ),
        ),
        if (_email != null && _email!.isNotEmpty) ...[
          const SizedBox(height: 4),
          Text(
            _email!,
            style: const TextStyle(color: AppColors.textMuted, fontSize: 13),
          ),
        ],
        const SizedBox(height: 24),

        // Session status pill
        Container(
          padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 6),
          decoration: BoxDecoration(
            color: AppColors.successGreenSubtle,
            borderRadius: BorderRadius.circular(20),
            border: Border.all(color: AppColors.successGreen),
          ),
          child: const Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              Icon(Icons.check_circle_rounded, color: AppColors.successGreen, size: 14),
              SizedBox(width: 6),
              Text(
                'Account Active & Synced',
                style: TextStyle(color: AppColors.successGreen, fontWeight: FontWeight.w700, fontSize: 11),
              ),
            ],
          ),
        ),
        const SizedBox(height: 40),

        // Sign Out Button
        SizedBox(
          width: double.infinity,
          height: 46,
          child: OutlinedButton.icon(
            style: OutlinedButton.styleFrom(
              foregroundColor: AppColors.danger,
              side: const BorderSide(color: AppColors.danger),
              shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(10)),
            ),
            onPressed: _logout,
            icon: const Icon(Icons.logout_rounded, size: 18),
            label: const Text('Sign out', style: TextStyle(fontWeight: FontWeight.w800, fontSize: 14)),
          ),
        ),
      ],
    );
  }

  Widget _buildAuthFormView() {
    return Container(
      constraints: const BoxConstraints(maxWidth: 420),
      padding: const EdgeInsets.all(24),
      decoration: BoxDecoration(
        color: AppColors.bgSurface,
        borderRadius: BorderRadius.circular(16),
        border: Border.all(color: AppColors.borderSubtle),
      ),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          // Logo & Brand Header
          Row(
            children: [
              Container(
                width: 28,
                height: 28,
                decoration: BoxDecoration(
                  color: AppColors.accent,
                  borderRadius: BorderRadius.circular(6),
                ),
                child: const Center(
                  child: Text(
                    'C',
                    style: TextStyle(color: AppColors.accentInk, fontWeight: FontWeight.w900, fontSize: 18),
                  ),
                ),
              ),
              const SizedBox(width: 10),
              Text.rich(
                TextSpan(children: [
                  TextSpan(text: 'Cine', style: headingFont(color: AppColors.textPrimary)),
                  TextSpan(text: 'log', style: headingFont(color: AppColors.accent)),
                ]),
                style: headingFont(fontSize: 18, fontWeight: FontWeight.w700, letterSpacing: -0.4),
              ),
            ],
          ),
          const SizedBox(height: 16),

          Text(
            _isLogin ? 'Welcome Back' : 'Create an Account',
            style: headingFont(
              fontSize: 22,
              fontWeight: FontWeight.w800,
              color: AppColors.textPrimary,
            ),
          ),
          const SizedBox(height: 4),
          Text(
            _isLogin
                ? 'Track your movies, TV shows, and sync ratings across devices.'
                : 'Join the community of cinephiles and track every episode.',
            style: const TextStyle(color: AppColors.textSecondary, fontSize: 12, height: 1.4),
          ),
          const SizedBox(height: 20),

          // Form fields
          if (!_isLogin) ...[
            TextField(
              controller: _usernameController,
              style: const TextStyle(color: AppColors.textPrimary, fontSize: 14),
              decoration: const InputDecoration(
                labelText: 'Username',
                prefixIcon: Icon(Icons.alternate_email_rounded, color: AppColors.textMuted, size: 18),
              ),
            ),
            const SizedBox(height: 12),
          ],

          TextField(
            controller: _emailController,
            keyboardType: TextInputType.emailAddress,
            style: const TextStyle(color: AppColors.textPrimary, fontSize: 14),
            decoration: const InputDecoration(
              labelText: 'Email',
              prefixIcon: Icon(Icons.mail_outline_rounded, color: AppColors.textMuted, size: 18),
            ),
          ),
          const SizedBox(height: 12),

          TextField(
            controller: _passwordController,
            obscureText: true,
            style: const TextStyle(color: AppColors.textPrimary, fontSize: 14),
            decoration: const InputDecoration(
              labelText: 'Password',
              prefixIcon: Icon(Icons.lock_outline_rounded, color: AppColors.textMuted, size: 18),
            ),
          ),
          const SizedBox(height: 20),

          // Submit Button
          SizedBox(
            width: double.infinity,
            height: 46,
            child: ElevatedButton(
              onPressed: _isLoading ? null : _submit,
              child: _isLoading
                  ? const SizedBox(width: 20, height: 20, child: CircularProgressIndicator(strokeWidth: 2, color: AppColors.textPrimary))
                  : Text(_isLogin ? 'Sign In' : 'Create Account', style: const TextStyle(fontWeight: FontWeight.w800, fontSize: 14)),
            ),
          ),
          const SizedBox(height: 12),

          // Switch between login & register
          Center(
            child: TextButton(
              onPressed: () => setState(() => _isLogin = !_isLogin),
              child: Text(
                _isLogin ? "Don't have an account? Sign up" : 'Already have an account? Sign in',
                style: const TextStyle(color: AppColors.textSecondary, fontSize: 12, fontWeight: FontWeight.w600),
              ),
            ),
          ),
        ],
      ),
    );
  }
}
