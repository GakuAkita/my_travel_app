import 'dart:io';

import 'package:firebase_auth/firebase_auth.dart';
import 'package:flutter/foundation.dart';
import 'package:google_sign_in/google_sign_in.dart';
import 'package:my_travel_app/core/exceptions/app_exception.dart';
import 'package:my_travel_app/data/repositories/auth/auth_repository.dart';

import '../../../ui/start/reset_pass/auth_error_codes.dart';
import '../../model/app_user/app_user.dart';

class AuthRepositoryFirebase implements AuthRepository {
  final FirebaseAuth _firebaseAuth;

  List<String> scopes = <String>['https://www.googleapis.com/auth/contacts.readonly'];

  AuthRepositoryFirebase({FirebaseAuth? firebaseAuth})
    : _firebaseAuth = firebaseAuth ?? FirebaseAuth.instance;

  @override
  Stream<AppUser?> get authStateChanges {
    return _firebaseAuth.authStateChanges().map((firebaseUser) {
      if (firebaseUser == null) {
        return null;
      }

      print("Detected AppUser change.");
      //FirebaseのUserをアプリのAppUserに変換
      return AppUser(uid: firebaseUser.uid, email: firebaseUser.email);
    });
  }

  @override
  Future<void> signInWithEmail({required String email, required String password}) async {
    try {
      await _firebaseAuth.signInWithEmailAndPassword(email: email, password: password);
    } on FirebaseAuthException catch (e) {
      throw AppException("Firebase Auth Error: ${e.message}");
    } catch (e) {
      throw AppException(e.toString());
    }
  }

  @override
  Future<void> signUpWithEmail({required String email, required String password}) async {
    try {
      await _firebaseAuth.createUserWithEmailAndPassword(email: email, password: password);
    } on FirebaseAuthException catch (e) {
      throw AppException("Firebase Auth Error: ${e.message}");
    } catch (e) {
      throw AppException(e.toString());
    }
  }

  @override
  Future<void> sendResetPassword(String email) async {
    try {
      await _firebaseAuth.sendPasswordResetEmail(email: email);
    } on FirebaseAuthException catch (e) {
      switch (e.code) {
        case AuthErrorCodes.invalidEmail:
          throw AppException("メールアドレスの形式が正しくありません", code: e.code);

        case AuthErrorCodes.userNotFound:
          throw AppException("指定されたメールアドレスのユーザーが存在しません", code: e.code);

        case AuthErrorCodes.tooManyRequests:
          throw AppException("リクエストが多すぎます。しばらく待ってからお試しください", code: e.code);

        default:
          throw AppException("Firebase:不明なエラーが発生しました", code: e.code);
      }
    } catch (e) {
      throw AppException("不明なエラーが発生しました", code: AuthErrorCodes.unknown);
    }
  }

  @override
  Future<void> signInWithGoogle() async {
    try {
      if (kIsWeb) {
        GoogleAuthProvider googleProvider = GoogleAuthProvider();
        await _firebaseAuth.signInWithPopup(googleProvider);
      } else if (Platform.isAndroid) {
        //https://github.com/flutter/flutter/issues/172073
        final GoogleSignIn googleSignIn = GoogleSignIn.instance;
        await googleSignIn.initialize(); /* 最初にinitializeをしないとだめ。 */

        final GoogleSignInAccount googleUser = await googleSignIn.authenticate();

        final GoogleSignInAuthentication googleAuth = googleUser.authentication;

        final credential = GoogleAuthProvider.credential(idToken: googleAuth.idToken);

        /* 明示的にリンクしなくても、勝手にリンクしてくれるらしい */
        await _firebaseAuth.signInWithCredential(credential);
      } else {
        throw AppException("Not implemented yet");
      }
    } on GoogleSignInException catch (e) {
      throw AppException(e.description ?? "Unknown", code: e.code.toString());
    } catch (e) {
      throw AppException(e.toString());
    }
  }

  @override
  Future<void> signOut() async {
    try {
      await _firebaseAuth.signOut();
    } on FirebaseAuthException catch (e) {
      throw AppException("Firebase Auth Error: ${e.message}");
    }
  }
}
