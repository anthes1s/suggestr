import {
  Body,
  Controller,
  Get,
  Post,
  Query,
  Request,
  UseGuards,
} from '@nestjs/common';
import { AuthService } from './auth.service';
import { SignUpDTO } from './dto/sign-up.dto';
import { SignInDTO } from './dto/sign-in.dto';
import { AuthGuard } from './guards/auth.guard';
import { Request as ExpressRequest } from 'express';
import { GoogleAuthGuard } from './guards/google-auth.guard';
import { VerifyEmailDTO } from './dto/verify-email.dto';

// TODO: Add Apple Authorization
@Controller('auth')
export class AuthController {
  constructor(private readonly auth: AuthService) {}

  @UseGuards(GoogleAuthGuard)
  @Get('/google')
  async google() {}

  @UseGuards(GoogleAuthGuard)
  @Get('/google/callback')
  async googleCallback(@Request() req: ExpressRequest) {
    return this.auth.googleSignIn(req.user);
  }

  @Post('/signup')
  async signUp(@Body() dto: SignUpDTO) {
    return this.auth.signUp(dto);
  }

  @Post('/signin')
  async signIn(@Body() dto: SignInDTO) {
    return this.auth.signIn(dto);
  }

  @UseGuards(AuthGuard)
  @Get('/refresh')
  async refresh(@Request() req: ExpressRequest) {
    return this.auth.refresh(req.user.id);
  }

  @Get('/verify-email')
  async verifyEmail(@Query() dto: VerifyEmailDTO) {
    return this.auth.verifyEmail(dto);
  }
}
